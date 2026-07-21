package com.auto.go.control;

import android.util.Log;

import java.io.BufferedReader;
import java.io.BufferedWriter;
import java.io.IOException;
import java.io.InputStreamReader;
import java.io.OutputStreamWriter;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.net.URLDecoder;
import java.nio.charset.StandardCharsets;
import java.util.Collections;
import java.util.HashMap;
import java.util.Map;

public final class HttpControlServer {

    public interface Handler {
        Response handle(Request request);
    }

    private static final String TAG = "HttpControlServer";

    private final int port;
    private final Handler handler;

    private volatile boolean running;
    private volatile ServerSocket serverSocket;
    private Thread acceptThread;

    public HttpControlServer(int port, Handler handler) {
        this.port = port;
        this.handler = handler;
    }

    public synchronized void start() {
        if (running) {
            return;
        }
        running = true;
        acceptThread = new Thread(this::runAcceptLoop, "AutoGo-HttpControl-Accept");
        acceptThread.start();
    }

    public synchronized void stop() {
        running = false;
        closeQuietly(serverSocket);
        serverSocket = null;
        if (acceptThread != null) {
            acceptThread.interrupt();
            acceptThread = null;
        }
    }

    private void runAcceptLoop() {
        try (ServerSocket socket = new ServerSocket()) {
            socket.setReuseAddress(true);
            socket.bind(new InetSocketAddress(port));
            serverSocket = socket;
            while (running) {
                Socket client = socket.accept();
                Thread clientThread = new Thread(() -> handleClient(client), "AutoGo-HttpControl-Client");
                clientThread.start();
            }
        } catch (IOException e) {
            if (running) {
                Log.e(TAG, "HTTP control server stopped unexpectedly: " + e.getMessage(), e);
            }
        } finally {
            serverSocket = null;
            running = false;
        }
    }

    private void handleClient(Socket client) {
        try (Socket socket = client;
                BufferedReader reader = new BufferedReader(new InputStreamReader(
                        socket.getInputStream(), StandardCharsets.UTF_8));
                BufferedWriter writer = new BufferedWriter(new OutputStreamWriter(
                        socket.getOutputStream(), StandardCharsets.UTF_8))) {

            Request request = readRequest(reader);
            Response response = request == null
                    ? Response.json(400, "{\"ok\":false,\"error\":\"bad request\"}")
                    : safeHandle(request, handler);
            writeResponse(writer, response);
        } catch (IOException e) {
            if (running) {
                Log.w(TAG, "HTTP control client closed with error: " + e.getMessage());
            }
        }
    }

    static Response safeHandle(Request request, Handler handler) {
        if (handler == null) {
            return Response.json(500, "{\"ok\":false,\"error\":\"service not ready\"}");
        }
        try {
            Response response = handler.handle(request);
            if (response == null) {
                return Response.json(500, "{\"ok\":false,\"error\":\"empty response\"}");
            }
            return response;
        } catch (Throwable t) {
            return Response.json(
                    500,
                    "{\"ok\":false,\"error\":\"" + escapeJson(messageOf(t)) + "\"}"
            );
        }
    }

    static Request readRequest(BufferedReader reader) throws IOException {
        String requestLine = reader.readLine();
        if (requestLine == null || requestLine.trim().isEmpty()) {
            return null;
        }

        String line;
        while ((line = reader.readLine()) != null && !line.isEmpty()) {
            // ignore headers
        }

        String[] parts = requestLine.split(" ");
        if (parts.length < 2) {
            return null;
        }

        String method = parts[0];
        String rawTarget = parts[1];
        String path = rawTarget;
        String query = "";
        int queryIndex = rawTarget.indexOf('?');
        if (queryIndex >= 0) {
            path = rawTarget.substring(0, queryIndex);
            query = rawTarget.substring(queryIndex + 1);
        }

        return new Request(method, path, parseQuery(query));
    }

    private static Map<String, String> parseQuery(String query) {
        if (query == null || query.isEmpty()) {
            return Collections.emptyMap();
        }

        Map<String, String> result = new HashMap<>();
        String[] pairs = query.split("&");
        for (String pair : pairs) {
            if (pair.isEmpty()) {
                continue;
            }
            int index = pair.indexOf('=');
            String key = index >= 0 ? pair.substring(0, index) : pair;
            String value = index >= 0 ? pair.substring(index + 1) : "";
            result.put(decode(key), decode(value));
        }
        return result;
    }

    private static String decode(String value) {
        try {
            return URLDecoder.decode(value == null ? "" : value, "UTF-8");
        } catch (Exception e) {
            return value == null ? "" : value;
        }
    }

    static void writeResponse(BufferedWriter writer, Response response) throws IOException {
        byte[] bytes = response.body.getBytes(StandardCharsets.UTF_8);
        writer.write("HTTP/1.1 " + response.statusCode + " " + statusText(response.statusCode) + "\r\n");
        writer.write("Content-Type: application/json; charset=UTF-8\r\n");
        writer.write("Content-Length: " + bytes.length + "\r\n");
        writer.write("Connection: close\r\n");
        writer.write("Access-Control-Allow-Origin: *\r\n");
        writer.write("\r\n");
        writer.write(response.body);
        writer.flush();
    }

    private static String statusText(int statusCode) {
        switch (statusCode) {
            case 200:
                return "OK";
            case 400:
                return "Bad Request";
            case 404:
                return "Not Found";
            case 405:
                return "Method Not Allowed";
            default:
                return "Internal Server Error";
        }
    }

    public static Response json(int statusCode, String body) {
        return Response.json(statusCode, body);
    }

    public static String okJson(String extraFields) {
        if (extraFields == null || extraFields.trim().isEmpty()) {
            return "{\"ok\":true}";
        }
        return "{\"ok\":true," + extraFields + "}";
    }

    public static String errorJson(String message) {
        return "{\"ok\":false,\"error\":\"" + escapeJson(message) + "\"}";
    }

    public static String jsonField(String name, String value) {
        return "\"" + escapeJson(name) + "\":\"" + escapeJson(value) + "\"";
    }

    public static String jsonField(String name, int value) {
        return "\"" + escapeJson(name) + "\":" + value;
    }

    private static String escapeJson(String value) {
        if (value == null) {
            return "";
        }
        return value
                .replace("\\", "\\\\")
                .replace("\"", "\\\"")
                .replace("\n", "\\n")
                .replace("\r", "\\r");
    }

    private static String messageOf(Throwable throwable) {
        if (throwable == null) {
            return "unknown error";
        }
        String message = throwable.getMessage();
        return message == null || message.trim().isEmpty()
                ? throwable.getClass().getSimpleName()
                : message;
    }

    private static void closeQuietly(ServerSocket socket) {
        if (socket != null) {
            try {
                socket.close();
            } catch (IOException ignored) {
            }
        }
    }

    public static final class Request {
        private final String method;
        private final String path;
        private final Map<String, String> query;

        private Request(String method, String path, Map<String, String> query) {
            this.method = method;
            this.path = path;
            this.query = query;
        }

        public String getMethod() {
            return method;
        }

        public String getPath() {
            return path;
        }

        public String getQuery(String name) {
            return query.get(name);
        }
    }

    public static final class Response {
        private final int statusCode;
        private final String body;

        private Response(int statusCode, String body) {
            this.statusCode = statusCode;
            this.body = body == null ? "{}" : body;
        }

        public static Response json(int statusCode, String body) {
            return new Response(statusCode, body);
        }
    }
}
