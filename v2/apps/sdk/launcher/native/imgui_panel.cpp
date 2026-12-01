#include <jni.h>
#include <GLES3/gl3.h>
#include "imgui.h"
#include <imgui_impl_opengl3.h>

extern "C" JNIEXPORT jlong JNICALL
Java_com_autogov_launcher_ImGuiPanel_create(JNIEnv*, jclass) {
    auto* context = ImGui::CreateContext();
    ImGui::SetCurrentContext(context);
    ImGui::GetIO().IniFilename = nullptr;
    if (!ImGui_ImplOpenGL3_Init("#version 300 es")) {
        ImGui::DestroyContext(context);
        return 0;
    }
    return reinterpret_cast<jlong>(context);
}

extern "C" JNIEXPORT jboolean JNICALL
Java_com_autogov_launcher_ImGuiPanel_draw(JNIEnv* env, jclass, jlong handle,
        jint width, jint height, jstring text, jfloat x, jfloat y, jboolean pressed) {
    if (!handle || width <= 0 || height <= 0) return JNI_FALSE;
    ImGui::SetCurrentContext(reinterpret_cast<ImGuiContext*>(handle));
    auto& io = ImGui::GetIO();
    io.DisplaySize = ImVec2(static_cast<float>(width), static_cast<float>(height));
    io.DeltaTime = 1.0f / 60.0f;
    io.AddMousePosEvent(x, y);
    io.AddMouseButtonEvent(0, pressed);
    ImGui_ImplOpenGL3_NewFrame();
    ImGui::NewFrame();
    ImGui::SetNextWindowPos(ImVec2(0, 0));
    ImGui::SetNextWindowSize(io.DisplaySize);
    ImGui::Begin("Script", nullptr, ImGuiWindowFlags_NoDecoration | ImGuiWindowFlags_NoMove);
    const char* value = env->GetStringUTFChars(text, nullptr);
    if (value) {
        ImGui::TextUnformatted(value);
        env->ReleaseStringUTFChars(text, value);
    }
    const bool clicked = ImGui::Button("Send event");
    ImGui::End();
    ImGui::Render();
    glViewport(0, 0, width, height);
    glClearColor(0.1f, 0.1f, 0.12f, 1.0f);
    glClear(GL_COLOR_BUFFER_BIT);
    ImGui_ImplOpenGL3_RenderDrawData(ImGui::GetDrawData());
    return clicked ? JNI_TRUE : JNI_FALSE;
}

extern "C" JNIEXPORT void JNICALL
Java_com_autogov_launcher_ImGuiPanel_drawImage(JNIEnv*, jclass, jlong handle,
        jint width, jint height, jint texture, jfloat left, jfloat top, jfloat right, jfloat bottom) {
    if (!handle || width <= 0 || height <= 0 || !texture) return;
    ImGui::SetCurrentContext(reinterpret_cast<ImGuiContext*>(handle));
    auto& io = ImGui::GetIO();
    io.DisplaySize = ImVec2(static_cast<float>(width), static_cast<float>(height));
    io.DeltaTime = 1.0f / 60.0f;
    ImGui_ImplOpenGL3_NewFrame();
    ImGui::NewFrame();
    ImGui::GetBackgroundDrawList()->AddImage(
            static_cast<ImTextureID>(static_cast<GLuint>(texture)), ImVec2(left, top), ImVec2(right, bottom));
    ImGui::Render();
    glViewport(0, 0, width, height);
    glClearColor(0.1f, 0.1f, 0.12f, 1.0f);
    glClear(GL_COLOR_BUFFER_BIT);
    ImGui_ImplOpenGL3_RenderDrawData(ImGui::GetDrawData());
}

extern "C" JNIEXPORT void JNICALL
Java_com_autogov_launcher_ImGuiPanel_destroy(JNIEnv*, jclass, jlong handle) {
    if (!handle) return;
    auto* context = reinterpret_cast<ImGuiContext*>(handle);
    ImGui::SetCurrentContext(context);
    ImGui_ImplOpenGL3_Shutdown();
    ImGui::DestroyContext(context);
}

