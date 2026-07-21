package com.auto.go.control;

import android.util.Log;

import java.io.BufferedReader;
import java.io.BufferedWriter;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.EOFException;
import java.io.IOException;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStreamWriter;
import java.io.PushbackInputStream;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;
import java.util.Collections;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Iterator;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.LinkedBlockingQueue;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.concurrent.atomic.AtomicInteger;

public final class ControlServer {

    public interface Handler {
        Response handle(Request request);
    }

    public static final int COMMAND_RUN_JS = 1;
    public static final int COMMAND_SHOW_UI = 2;
    public static final int COMMAND_CLOSE_UI = 3;
    public static final int COMMAND_MOVE_BALL = 4;
    public static final int COMMAND_SET_PID = 5;
    public static final int COMMAND_ALERT = 6;
    public static final int COMMAND_INPUT_ALERT = 7;
    public static final int COMMAND_TOAST = 8;

    public static final int STATUS_OK = 0;
    public static final int STATUS_INVALID_COMMAND = 1;
    public static final int STATUS_INVALID_REQUEST = 2;
    public static final int STATUS_INTERNAL_ERROR = 3;
    public static final int STATUS_JS_ERROR = 4;
    public static final int STATUS_EVENT = 5;

    private static final String TAG = "ControlServer";
    private static final int COMMAND_BYTES = 4;
    private static final int STATUS_BYTES = 4;
    private static final int MAX_BODY_BYTES = 10 * 1024 * 1024;
    private static final int PROTOCOL_PEEK_BYTES = 8;
    private static final String[] HTTP_METHOD_PREFIXES = {
            "GET ",
            "POST ",
            "PUT ",
            "DELETE ",
            "PATCH ",
            "HEAD ",
            "OPTIONS "
    };

    private final int port;
    private final Handler handler;
    private final HttpControlServer.Handler httpHandler;
    private final Set<ClientSession> clients = Collections.synchronizedSet(new HashSet<>());
    private final Object subscriptionLock = new Object();
    private final Map<String, ClientSession> contextOwners = new HashMap<>();
    private final AtomicInteger nextClientId = new AtomicInteger(1);

    private volatile boolean running;
    private volatile ServerSocket serverSocket;
    private Thread acceptThread;

    public ControlServer(int port, Handler handler, HttpControlServer.Handler httpHandler) {
        this.port = port;
        this.handler = handler;
        this.httpHandler = httpHandler;
    }

    public synchronized void start() {
        if (running) {
            return;
        }
        running = true;
        acceptThread = new Thread(this::runAcceptLoop, "AutoGo-Control-Accept");
        acceptThread.start();
    }

    public synchronized void stop() {
        running = false;
        closeQuietly(serverSocket);
        serverSocket = null;

        synchronized (clients) {
            for (ClientSession client : clients) {
                client.close();
            }
            clients.clear();
        }
        synchronized (subscriptionLock) {
            contextOwners.clear();
        }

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
                Thread clientThread = new Thread(() -> handleClient(client), "AutoGo-Control-Client");
                clientThread.start();
            }
        } catch (IOException e) {
            if (running) {
                Log.e(TAG, "Control server stopped unexpectedly: " + e.getMessage(), e);
            }
        } finally {
            closeQuietly(serverSocket);
            serverSocket = null;
            running = false;
        }
    }

    private void handleClient(Socket client) {
        try (Socket localClient = client;
                PushbackInputStream input = new PushbackInputStream(localClient.getInputStream(), PROTOCOL_PEEK_BYTES)) {
            if (looksLikeHttp(input)) {
                handleHttpClient(localClient, input);
            } else {
                handleBinaryClient(localClient, input);
            }
        } catch (IOException e) {
            if (running) {
                Log.w(TAG, "Control client closed with error: " + e.getMessage());
            }
        }
    }

    private void handleHttpClient(Socket client, InputStream inputStream) throws IOException {
        try (BufferedReader reader = new BufferedReader(new InputStreamReader(inputStream, StandardCharsets.UTF_8));
                BufferedWriter writer = new BufferedWriter(new OutputStreamWriter(client.getOutputStream(), StandardCharsets.UTF_8))) {
            HttpControlServer.Request request = HttpControlServer.readRequest(reader);
            HttpControlServer.Response response = request == null
                    ? HttpControlServer.json(400, HttpControlServer.errorJson("bad request"))
                    : HttpControlServer.safeHandle(request, httpHandler);
            HttpControlServer.writeResponse(writer, response);
        }
    }

    private void handleBinaryClient(Socket client, InputStream inputStream) throws IOException {
        ClientSession session = null;
        try (DataInputStream input = new DataInputStream(inputStream);
                DataOutputStream output = new DataOutputStream(client.getOutputStream())) {
            session = new ClientSession(nextClientId.getAndIncrement(), client, output);
            clients.add(session);
            while (running) {
                Request request = readRequest(session, input);

                Response response;
                try {
                    response = handler.handle(request);
                    if (response == null) {
                        response = Response.error(request.messageId, STATUS_INTERNAL_ERROR, "empty response");
                    }
                } catch (Throwable t) {
                    response = Response.error(request.messageId, STATUS_INTERNAL_ERROR, messageOf(t));
                }

                session.writeResponse(response);
            }
        } catch (EOFException ignored) {
        } catch (IOException e) {
            if (running) {
                Log.w(TAG, "Binary control client closed with error: " + e.getMessage());
            }
        } finally {
            if (session != null) {
                session.close();
                removeContextOwners(session);
                clients.remove(session);
            }
        }
    }

    public void bindContextOwner(String contextId, int clientId) {
        if (contextId == null || contextId.trim().isEmpty()) {
            return;
        }

        ClientSession session = findClientSession(clientId);
        if (session == null) {
            return;
        }

        synchronized (subscriptionLock) {
            contextOwners.put(contextId, session);
        }
    }

    public void clearContextOwner(String contextId) {
        if (contextId == null || contextId.trim().isEmpty()) {
            return;
        }

        synchronized (subscriptionLock) {
            contextOwners.remove(contextId);
        }
    }

    public boolean emitMessageToContext(String contextId, String message) {
        ClientSession session;
        synchronized (subscriptionLock) {
            session = contextOwners.get(contextId);
        }
        if (session == null) {
            return false;
        }

        try {
            session.writeEvent(contextId, message);
            return true;
        } catch (IOException e) {
            Log.w(TAG, "Failed to emit JS message: " + e.getMessage());
            clients.remove(session);
            session.close();
            return false;
        }
    }

    private Request readRequest(ClientSession session, DataInputStream input) throws IOException {
        int messageId = input.readInt();
        int bodyLength = input.readInt();
        if (bodyLength < COMMAND_BYTES || bodyLength > MAX_BODY_BYTES) {
            throw new IOException("Invalid request body length: " + bodyLength);
        }

        byte[] body = new byte[bodyLength];
        input.readFully(body);

        ByteBuffer buffer = ByteBuffer.wrap(body).order(ByteOrder.BIG_ENDIAN);
        int command = buffer.getInt();
        byte[] payload = new byte[buffer.remaining()];
        buffer.get(payload);
        return new Request(messageId, session.getClientId(), command, payload);
    }

    private void removeContextOwners(ClientSession session) {
        synchronized (subscriptionLock) {
            Iterator<Map.Entry<String, ClientSession>> iterator = contextOwners.entrySet().iterator();
            while (iterator.hasNext()) {
                if (iterator.next().getValue() == session) {
                    iterator.remove();
                }
            }
        }
    }

    private ClientSession findClientSession(int clientId) {
        synchronized (clients) {
            for (ClientSession session : clients) {
                if (session.getClientId() == clientId) {
                    return session;
                }
            }
        }
        return null;
    }

    private static void writeFrame(DataOutputStream output, int messageId, int status, byte[] payload) throws IOException {
        byte[] safePayload = payload != null ? payload : new byte[0];
        output.writeInt(messageId);
        output.writeInt(STATUS_BYTES + safePayload.length);
        output.writeInt(status);
        output.write(safePayload);
        output.flush();
    }

    public static ByteBuffer payloadBuffer(Request request) {
        return ByteBuffer.wrap(request.payload).order(ByteOrder.BIG_ENDIAN);
    }

    public static int readInt(ByteBuffer buffer) throws IOException {
        ensureRemaining(buffer, 4);
        return buffer.getInt();
    }

    public static String readString(ByteBuffer buffer) throws IOException {
        ensureRemaining(buffer, 4);
        int length = buffer.getInt();
        if (length < 0 || length > buffer.remaining()) {
            throw new IOException("Invalid string length: " + length);
        }
        byte[] bytes = new byte[length];
        buffer.get(bytes);
        return new String(bytes, StandardCharsets.UTF_8);
    }

    public static byte[] singleStringPayload(String value) {
        try {
            ByteArrayOutputStream bytes = new ByteArrayOutputStream();
            DataOutputStream output = new DataOutputStream(bytes);
            writeString(output, value);
            output.flush();
            return bytes.toByteArray();
        } catch (IOException e) {
            return new byte[0];
        }
    }

    public static byte[] twoStringPayload(String first, String second) {
        try {
            ByteArrayOutputStream bytes = new ByteArrayOutputStream();
            DataOutputStream output = new DataOutputStream(bytes);
            writeString(output, first);
            writeString(output, second);
            output.flush();
            return bytes.toByteArray();
        } catch (IOException e) {
            return new byte[0];
        }
    }

    public static void writeString(DataOutputStream output, String value) throws IOException {
        byte[] bytes = value == null ? new byte[0] : value.getBytes(StandardCharsets.UTF_8);
        output.writeInt(bytes.length);
        output.write(bytes);
    }

    public static Response ok(int messageId) {
        return new Response(messageId, STATUS_OK, new byte[0]);
    }

    public static Response ok(int messageId, String payload) {
        return new Response(messageId, STATUS_OK, singleStringPayload(payload));
    }

    public static Response error(int messageId, int status, String payload) {
        return new Response(messageId, status, singleStringPayload(payload));
    }

    private static void ensureRemaining(ByteBuffer buffer, int required) throws IOException {
        if (buffer.remaining() < required) {
            throw new IOException("Unexpected end of payload");
        }
    }

    private static void closeQuietly(ServerSocket socket) {
        if (socket != null) {
            try {
                socket.close();
            } catch (IOException ignored) {
            }
        }
    }

    private static void closeQuietly(Socket socket) {
        if (socket != null) {
            try {
                socket.close();
            } catch (IOException ignored) {
            }
        }
    }

    private static String messageOf(Throwable throwable) {
        String message = throwable.getMessage();
        return message == null || message.trim().isEmpty()
                ? throwable.getClass().getSimpleName()
                : message;
    }

    private static boolean looksLikeHttp(PushbackInputStream input) throws IOException {
        byte[] prefix = new byte[PROTOCOL_PEEK_BYTES];
        int count = input.read(prefix);
        if (count <= 0) {
            return false;
        }
        input.unread(prefix, 0, count);
        return hasHttpMethodPrefix(prefix, count);
    }

    private static boolean hasHttpMethodPrefix(byte[] prefix, int length) {
        for (int i = 0; i < length; i++) {
            int value = prefix[i] & 0xFF;
            if (value < 0x20 || value > 0x7E) {
                return false;
            }
        }

        String requestStart = new String(prefix, 0, length, StandardCharsets.US_ASCII);
        for (String method : HTTP_METHOD_PREFIXES) {
            if (method.startsWith(requestStart) || requestStart.startsWith(method)) {
                return true;
            }
        }
        return false;
    }

    private static final class ClientSession {
        private final int clientId;
        private final Socket socket;
        private final DataOutputStream output;
        private final LinkedBlockingQueue<OutgoingFrame> outgoingFrames = new LinkedBlockingQueue<>();
        private final AtomicBoolean closed = new AtomicBoolean(false);
        private final Thread writerThread;

        private ClientSession(int clientId, Socket socket, DataOutputStream output) {
            this.clientId = clientId;
            this.socket = socket;
            this.output = output;
            this.writerThread = new Thread(this::runWriterLoop, "AutoGo-Control-Writer-" + clientId);
            this.writerThread.start();
        }

        private int getClientId() {
            return clientId;
        }

        private void writeResponse(Response response) throws IOException {
            enqueueFrame(new OutgoingFrame(response.messageId, response.status, response.payload));
        }

        private void writeEvent(String contextId, String message) throws IOException {
            enqueueFrame(new OutgoingFrame(0, STATUS_EVENT, twoStringPayload(contextId, message)));
        }

        private void close() {
            if (closed.compareAndSet(false, true)) {
                writerThread.interrupt();
            }
            closeQuietly(socket);
        }

        private void enqueueFrame(OutgoingFrame frame) throws IOException {
            if (closed.get()) {
                throw new IOException("session closed");
            }
            if (!outgoingFrames.offer(frame)) {
                throw new IOException("failed to enqueue outgoing frame");
            }
        }

        private void runWriterLoop() {
            try {
                while (!closed.get()) {
                    OutgoingFrame frame = outgoingFrames.take();
                    writeFrame(output, frame.messageId, frame.status, frame.payload);
                }
            } catch (InterruptedException ignored) {
                Thread.currentThread().interrupt();
            } catch (IOException e) {
                Log.w(TAG, "Failed to write control frame: " + e.getMessage());
                close();
            }
        }
    }

    private static final class OutgoingFrame {
        private final int messageId;
        private final int status;
        private final byte[] payload;

        private OutgoingFrame(int messageId, int status, byte[] payload) {
            this.messageId = messageId;
            this.status = status;
            this.payload = payload != null ? payload : new byte[0];
        }
    }

    public static final class Request {
        private final int messageId;
        private final int clientId;
        private final int command;
        private final byte[] payload;

        private Request(int messageId, int clientId, int command, byte[] payload) {
            this.messageId = messageId;
            this.clientId = clientId;
            this.command = command;
            this.payload = payload;
        }

        public int getMessageId() {
            return messageId;
        }

        public int getCommand() {
            return command;
        }

        public int getClientId() {
            return clientId;
        }

        public byte[] getPayload() {
            return payload;
        }
    }

    public static final class Response {
        private final int messageId;
        private final int status;
        private final byte[] payload;

        private Response(int messageId, int status, byte[] payload) {
            this.messageId = messageId;
            this.status = status;
            this.payload = payload;
        }

        private static Response error(int messageId, int status, String payload) {
            return ControlServer.error(messageId, status, payload);
        }
    }
}
