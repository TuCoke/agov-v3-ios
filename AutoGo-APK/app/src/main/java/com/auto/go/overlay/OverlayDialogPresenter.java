package com.auto.go.overlay;

import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.graphics.PixelFormat;
import android.os.Build;
import android.os.Handler;
import android.text.InputType;
import android.view.Gravity;
import android.view.LayoutInflater;
import android.view.View;
import android.view.WindowManager;
import android.widget.Button;
import android.widget.EditText;
import android.widget.TextView;
import android.view.inputmethod.InputMethodManager;

import com.auto.go.R;

import java.util.concurrent.CountDownLatch;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicReference;

public class OverlayDialogPresenter {

    private final Context context;
    private final Handler handler;
    private final WindowManager windowManager;
    private final OverlayToastPresenter toastPresenter;

    private View floatingAlertView;
    private View floatingInputView;

    public OverlayDialogPresenter(Context context, Handler handler, OverlayToastPresenter toastPresenter) {
        this.context = context;
        this.handler = handler;
        this.toastPresenter = toastPresenter;
        this.windowManager = (WindowManager) context.getSystemService(Context.WINDOW_SERVICE);
    }

    public void showAlert(AlertRequest request) {
        handler.post(() -> {
            dismissAlert();
            floatingAlertView = LayoutInflater.from(context).inflate(R.layout.floating_alert, null);

            TextView titleTextView = floatingAlertView.findViewById(R.id.floating_alert_title);
            TextView messageTextView = floatingAlertView.findViewById(R.id.floating_alert_message);
            titleTextView.setText(request.getTitle());
            messageTextView.setText(request.getMessage());

            Button copyButton = floatingAlertView.findViewById(R.id.floating_alert_copy_button);
            if (request.isShowCopyButton()) {
                copyButton.setOnClickListener(v -> {
                    ClipboardManager clipboard = (ClipboardManager) context.getSystemService(Context.CLIPBOARD_SERVICE);
                    ClipData clip = ClipData.newPlainText("Copied Text", request.getMessage());
                    clipboard.setPrimaryClip(clip);
                    toastPresenter.show("复制成功", 2000);
                });
            } else {
                copyButton.setVisibility(View.GONE);
            }

            Button okButton = floatingAlertView.findViewById(R.id.floating_alert_ok_button);
            okButton.setOnClickListener(v -> {
                dismissAlert();
                if (request.getLatch() != null) {
                    request.getLatch().countDown();
                }
            });

            WindowManager.LayoutParams params = new WindowManager.LayoutParams(
                    WindowManager.LayoutParams.WRAP_CONTENT,
                    WindowManager.LayoutParams.WRAP_CONTENT,
                    overlayWindowType(),
                    WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                            | WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL
                            | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN,
                    PixelFormat.TRANSLUCENT
            );
            params.gravity = Gravity.CENTER;

            windowManager.addView(floatingAlertView, params);
        });
    }

    public void dismissAll() {
        dismissAlert();
        dismissInput();
    }

    public void dismissAlert() {
        if (floatingAlertView == null) {
            return;
        }
        if (floatingAlertView.isAttachedToWindow()) {
            windowManager.removeView(floatingAlertView);
        }
        floatingAlertView = null;
    }

    public int showBlockingAlert(String title, String message, String btn1Text, String btn2Text) {
        CountDownLatch latch = new CountDownLatch(1);
        AtomicInteger result = new AtomicInteger(-1);
        handler.post(() -> {
            dismissAlert();
            floatingAlertView = LayoutInflater.from(context).inflate(R.layout.floating_alert, null);

            TextView titleTextView = floatingAlertView.findViewById(R.id.floating_alert_title);
            TextView messageTextView = floatingAlertView.findViewById(R.id.floating_alert_message);
            Button btn1 = floatingAlertView.findViewById(R.id.floating_alert_copy_button);
            Button btn2 = floatingAlertView.findViewById(R.id.floating_alert_ok_button);

            titleTextView.setText(title == null ? "" : title);
            messageTextView.setText(message == null ? "" : message);

            String safeBtn1Text = btn1Text == null ? "" : btn1Text;
            String safeBtn2Text = btn2Text == null ? "" : btn2Text;
            if (safeBtn1Text.isEmpty() && safeBtn2Text.isEmpty()) {
                safeBtn1Text = "确定";
            }

            if (safeBtn1Text.isEmpty()) {
                btn1.setVisibility(View.GONE);
            } else {
                btn1.setVisibility(View.VISIBLE);
                btn1.setText(safeBtn1Text);
                btn1.setOnClickListener(v -> {
                    result.set(0);
                    dismissAlert();
                    latch.countDown();
                });
            }

            if (safeBtn2Text.isEmpty()) {
                btn2.setVisibility(View.GONE);
            } else {
                btn2.setVisibility(View.VISIBLE);
                btn2.setText(safeBtn2Text);
                btn2.setOnClickListener(v -> {
                    result.set(1);
                    dismissAlert();
                    latch.countDown();
                });
            }

            WindowManager.LayoutParams params = createDialogParams(true);
            windowManager.addView(floatingAlertView, params);
        });
        awaitLatch(latch);
        return result.get();
    }

    public InputAlertResult showBlockingInputAlert(
            String title,
            String message,
            String placeholder,
            String defaultText,
            String btn1Text,
            String btn2Text,
            boolean multiline,
            boolean numeric
    ) {
        CountDownLatch latch = new CountDownLatch(1);
        AtomicBoolean confirmed = new AtomicBoolean(false);
        AtomicReference<String> textRef = new AtomicReference<>("");
        handler.post(() -> {
            dismissInput();
            floatingInputView = LayoutInflater.from(context).inflate(R.layout.floating_input_alert, null);

            TextView titleTextView = floatingInputView.findViewById(R.id.floating_input_title);
            TextView messageTextView = floatingInputView.findViewById(R.id.floating_input_message);
            EditText inputEditText = floatingInputView.findViewById(R.id.floating_input_edit_text);
            Button btn1 = floatingInputView.findViewById(R.id.floating_input_btn1);
            Button btn2 = floatingInputView.findViewById(R.id.floating_input_btn2);

            titleTextView.setText(title == null ? "" : title);
            String safeMessage = message == null ? "" : message;
            if (safeMessage.isEmpty()) {
                messageTextView.setVisibility(View.GONE);
            } else {
                messageTextView.setVisibility(View.VISIBLE);
                messageTextView.setText(safeMessage);
            }

            inputEditText.setHint(placeholder == null ? "" : placeholder);
            inputEditText.setText(defaultText == null ? "" : defaultText);
            inputEditText.setSelection(inputEditText.getText().length());
            if (numeric) {
                inputEditText.setInputType(
                        InputType.TYPE_CLASS_NUMBER
                                | InputType.TYPE_NUMBER_FLAG_DECIMAL
                                | InputType.TYPE_NUMBER_FLAG_SIGNED
                );
                inputEditText.setSingleLine(true);
            } else if (multiline) {
                inputEditText.setInputType(
                        InputType.TYPE_CLASS_TEXT
                                | InputType.TYPE_TEXT_FLAG_MULTI_LINE
                                | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES
                );
                inputEditText.setSingleLine(false);
                inputEditText.setMinLines(3);
                inputEditText.setMaxLines(6);
                inputEditText.setGravity(Gravity.TOP | Gravity.START);
            } else {
                inputEditText.setInputType(InputType.TYPE_CLASS_TEXT);
                inputEditText.setSingleLine(true);
            }

            String safeBtn1Text = btn1Text == null ? "" : btn1Text;
            String safeBtn2Text = btn2Text == null ? "" : btn2Text;
            if (safeBtn1Text.isEmpty() && safeBtn2Text.isEmpty()) {
                safeBtn2Text = "确定";
            }

            if (safeBtn1Text.isEmpty()) {
                btn1.setVisibility(View.GONE);
            } else {
                btn1.setVisibility(View.VISIBLE);
                btn1.setText(safeBtn1Text);
                btn1.setOnClickListener(v -> {
                    hideKeyboard(inputEditText);
                    dismissInput();
                    latch.countDown();
                });
            }

            if (safeBtn2Text.isEmpty()) {
                btn2.setVisibility(View.GONE);
            } else {
                btn2.setVisibility(View.VISIBLE);
                btn2.setText(safeBtn2Text);
                btn2.setOnClickListener(v -> {
                    confirmed.set(true);
                    textRef.set(String.valueOf(inputEditText.getText()));
                    hideKeyboard(inputEditText);
                    dismissInput();
                    latch.countDown();
                });
            }

            WindowManager.LayoutParams params = createDialogParams(false);
            windowManager.addView(floatingInputView, params);
            inputEditText.post(() -> {
                inputEditText.requestFocus();
                inputEditText.setSelection(inputEditText.getText().length());
                InputMethodManager inputMethodManager =
                        (InputMethodManager) context.getSystemService(Context.INPUT_METHOD_SERVICE);
                if (inputMethodManager != null) {
                    inputMethodManager.showSoftInput(inputEditText, InputMethodManager.SHOW_IMPLICIT);
                }
            });
        });
        awaitLatch(latch);
        return new InputAlertResult(textRef.get(), confirmed.get());
    }

    public void dismissInput() {
        if (floatingInputView == null) {
            return;
        }
        if (floatingInputView.isAttachedToWindow()) {
            windowManager.removeView(floatingInputView);
        }
        floatingInputView = null;
    }

    private WindowManager.LayoutParams createDialogParams(boolean notFocusable) {
        int flags = WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN
                | WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL;
        if (notFocusable) {
            flags |= WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE;
        }

        WindowManager.LayoutParams params = new WindowManager.LayoutParams(
                WindowManager.LayoutParams.WRAP_CONTENT,
                WindowManager.LayoutParams.WRAP_CONTENT,
                overlayWindowType(),
                flags,
                PixelFormat.TRANSLUCENT
        );
        params.gravity = Gravity.CENTER;
        if (!notFocusable) {
            params.softInputMode = WindowManager.LayoutParams.SOFT_INPUT_STATE_VISIBLE
                    | WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE;
        }
        return params;
    }

    private void hideKeyboard(View view) {
        InputMethodManager inputMethodManager =
                (InputMethodManager) context.getSystemService(Context.INPUT_METHOD_SERVICE);
        if (inputMethodManager != null && view != null) {
            inputMethodManager.hideSoftInputFromWindow(view.getWindowToken(), 0);
        }
    }

    private void awaitLatch(CountDownLatch latch) {
        try {
            latch.await();
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }

    private int overlayWindowType() {
        return Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                : WindowManager.LayoutParams.TYPE_PHONE;
    }
}
