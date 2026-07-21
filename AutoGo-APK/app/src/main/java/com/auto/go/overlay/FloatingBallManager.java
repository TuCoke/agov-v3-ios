package com.auto.go.overlay;

import android.animation.Animator;
import android.animation.AnimatorSet;
import android.animation.ObjectAnimator;
import android.animation.ValueAnimator;
import android.content.Context;
import android.graphics.PixelFormat;
import android.os.Build;
import android.util.DisplayMetrics;
import android.view.Display;
import android.view.Gravity;
import android.view.LayoutInflater;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;
import android.view.animation.BounceInterpolator;
import android.widget.FrameLayout;
import android.widget.ImageView;

import androidx.annotation.NonNull;

import com.auto.go.R;
import com.auto.go.common.system.OverlayPermissionChecker;

/**
 * 悬浮球管理器
 * 负责悬浮球的显示、拖动、菜单展开等UI操作
 */
public class FloatingBallManager {
    
    // ==================== 常量 ====================
    
    private static final int DEFAULT_VIEW_WIDTH_DP = 30;
    private static final int ICON_SPACING_PX = 20;  // 像素，不是dp
    private static final int EDGE_OFFSET_DP = 10;
    
    // ==================== UI组件 ====================
    
    private final Context context;
    private final WindowManager windowManager;
    private final FloatingBallCallback callback;
    
    private View floatViewSmall;
    private View floatViewBig;
    private FrameLayout btnClose;
    private FrameLayout btnPause;
    private FrameLayout btnStart;
    private FrameLayout btnLogo;
    private FrameLayout floatImageView;
    private ImageView btnStartIcon;
    private ImageView btnPauseIcon;
    
    // ==================== 状态 ====================
    
    private WindowManager.LayoutParams layoutParams;
    private int deviceWidth;
    private int deviceHeight;
    private int smallFloatSize;
    private int viewWidth;
    private int spacing;
    private int edgeOffset;
    private boolean isSmallFloat = true;
    private boolean isShowing = false;
    private FloatPosition position = FloatPosition.RIGHT;
    private int moveRawX;
    
    public enum FloatPosition {
        LEFT, RIGHT
    }
    
    public interface FloatingBallCallback {
        void onStartClicked();
        void onPauseClicked();
        void onCloseClicked();
    }
    
    public FloatingBallManager(Context context, FloatingBallCallback callback) {
        this.context = context;
        this.callback = callback;
        this.windowManager = (WindowManager) context.getSystemService(Context.WINDOW_SERVICE);
        
        initDimensions();
        initViews();
        initLayoutParams();
        setupClickListeners();
    }
    
    // ==================== 初始化方法 ====================
    
    private void initDimensions() {
        Display display = windowManager.getDefaultDisplay();
        DisplayMetrics metrics = new DisplayMetrics();
        display.getRealMetrics(metrics);
        
        deviceWidth = metrics.widthPixels;
        deviceHeight = metrics.heightPixels;
        viewWidth = DEFAULT_VIEW_WIDTH_DP;
        spacing = ICON_SPACING_PX;  // 直接使用像素值，不转换
        edgeOffset = dpToPx(EDGE_OFFSET_DP);
        smallFloatSize = dpToPx(viewWidth);
    }
    
    private void initViews() {
        LayoutInflater inflater = LayoutInflater.from(context);
        
        // 小悬浮球
        floatViewSmall = inflater.inflate(R.layout.float_small, null);
        floatViewSmall.setOnTouchListener(new FloatingOnTouchListener());
        
        floatImageView = floatViewSmall.findViewById(R.id.float_img);
        floatImageView.post(() -> viewWidth = floatImageView.getWidth());
        
        // 大悬浮球（展开菜单）
        floatViewBig = inflater.inflate(R.layout.float_big, null);
        
        btnLogo = floatViewBig.findViewById(R.id.btn_logo);
        btnClose = floatViewBig.findViewById(R.id.btn_close);
        btnPause = floatViewBig.findViewById(R.id.btn_pause);
        btnStart = floatViewBig.findViewById(R.id.btn_open);
        btnStartIcon = btnStart.findViewById(R.id.btn_open_);
        btnPauseIcon = btnPause.findViewById(R.id.btn_pause_);
    }
    
    private void initLayoutParams() {
        layoutParams = new WindowManager.LayoutParams();
        
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            layoutParams.type = WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY;
        } else {
            layoutParams.type = WindowManager.LayoutParams.TYPE_SYSTEM_ALERT;
        }
        
        layoutParams.format = PixelFormat.RGBA_8888;
        layoutParams.gravity = Gravity.START | Gravity.TOP;
        layoutParams.flags = WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL
                | WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                | WindowManager.LayoutParams.FLAG_TRANSLUCENT_STATUS
                | WindowManager.LayoutParams.FLAG_FULLSCREEN
                | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN
                | WindowManager.LayoutParams.FLAG_LAYOUT_NO_LIMITS;
        
        layoutParams.width = smallFloatSize;
        layoutParams.height = smallFloatSize;
        layoutParams.x = deviceWidth - smallFloatSize + edgeOffset;
        layoutParams.y = (int) (deviceHeight * 0.5);
    }
    
    private void setupClickListeners() {
        btnLogo.setOnClickListener(v -> closeMenu());
        btnClose.setOnClickListener(v -> callback.onCloseClicked());
        btnPause.setOnClickListener(v -> callback.onPauseClicked());
        btnStart.setOnClickListener(v -> callback.onStartClicked());
    }
    
    // ==================== 公共方法 ====================
    
    /**
     * 显示悬浮球
     */
    public boolean show() {
        boolean canShow = Build.VERSION.SDK_INT < Build.VERSION_CODES.M
                || OverlayPermissionChecker.canDrawOverlaysCompat(context);
        if (canShow && !isShowing) {
            isSmallFloat = true;
            windowManager.addView(floatViewSmall, layoutParams);
            isShowing = true;
            return true;
        }
        return false;
    }
    
    /**
     * 隐藏悬浮球
     */
    public void hide() {
        if (isShowing) {
            try {
                if (isSmallFloat) {
                    windowManager.removeView(floatViewSmall);
                } else {
                    windowManager.removeView(floatViewBig);
                }
            } catch (Exception e) {
                // ignore
            }
            isShowing = false;
        }
    }
    
    /**
     * 更新屏幕方向
     */
    public void updateOrientation() {
        float ratio = (float) layoutParams.y / deviceHeight;
        
        Display display = windowManager.getDefaultDisplay();
        DisplayMetrics metrics = new DisplayMetrics();
        display.getRealMetrics(metrics);
        
        deviceWidth = metrics.widthPixels;
        deviceHeight = metrics.heightPixels;
        
        layoutParams.x = (position == FloatPosition.LEFT) ? -edgeOffset : deviceWidth - smallFloatSize + edgeOffset;
        layoutParams.width = smallFloatSize;
        layoutParams.height = smallFloatSize;
        layoutParams.y = (int) (ratio * deviceHeight);
        
        try {
            if (isSmallFloat) {
                if (floatViewSmall.isAttachedToWindow()) {
                    windowManager.updateViewLayout(floatViewSmall, layoutParams);
                }
            } else {
                // 先移除大悬浮球
                if (floatViewBig.isAttachedToWindow()) {
                    windowManager.removeView(floatViewBig);
                }
                // 再添加小悬浮球
                if (!floatViewSmall.isAttachedToWindow()) {
                    windowManager.addView(floatViewSmall, layoutParams);
                } else {
                    windowManager.updateViewLayout(floatViewSmall, layoutParams);
                }
                isSmallFloat = true;
            }
        } catch (Exception e) {
            // 忽略窗口操作异常，避免屏幕旋转时崩溃
        }
    }
    
    /**
     * 移动悬浮球到指定位置
     * @param side 0=左边, 1=右边
     * @param y Y坐标
     */
    public void moveTo(int side, int y) {
        if (side == 0) {
            position = FloatPosition.LEFT;
            layoutParams.x = -edgeOffset;
        } else {
            position = FloatPosition.RIGHT;
            layoutParams.x = deviceWidth - smallFloatSize + edgeOffset;
        }
        
        layoutParams.y = y;
        
        if (isSmallFloat && isShowing) {
            windowManager.updateViewLayout(floatViewSmall, layoutParams);
        }
    }
    
    /**
     * 设置为运行状态UI
     */
    public void setRunningState() {
        btnStartIcon.setImageResource(R.drawable.ic_stop_black_48dp);
        btnStart.setBackgroundResource(R.drawable.rounded_button_background_stop);
        btnLogo.setBackgroundResource(R.drawable.rounded_button_background_logo_run);
        floatImageView.setBackgroundResource(R.drawable.rounded_button_background_logo_run);
        closeMenuIfExpanded();  // 收缩菜单（如果展开了）
    }
    
    /**
     * 设置为停止状态UI
     */
    public void setStoppedState() {
        btnStartIcon.setImageResource(R.drawable.ic_play_arrow_black_48dp);
        btnStart.setBackgroundResource(R.drawable.rounded_button_background_open);
        btnLogo.setBackgroundResource(R.drawable.rounded_button_background_logo);
        floatImageView.setBackgroundResource(R.drawable.rounded_button_background_logo);
        btnPauseIcon.setImageResource(R.drawable.ic_pause_black_48dp);
        closeMenuIfExpanded();  // 收缩菜单（如果展开了）
    }
    
    /**
     * 设置为暂停状态UI
     */
    public void setPausedState() {
        btnPauseIcon.setImageResource(R.drawable.ic_restore_black_48dp);
        closeMenuIfExpanded();  // 收缩菜单（如果展开了）
    }
    
    /**
     * 设置为恢复状态UI
     */
    public void setResumedState() {
        btnPauseIcon.setImageResource(R.drawable.ic_pause_black_48dp);
        closeMenuIfExpanded();  // 收缩菜单（如果展开了）
    }
    
    /**
     * 如果菜单已展开，则收缩菜单
     */
    private void closeMenuIfExpanded() {
        if (!isSmallFloat) {
            closeMenu();
        }
    }
    
    
    // ==================== 菜单动画 ====================
    
    private void showMenu() {
        if (position == FloatPosition.LEFT) {
            animateMenu(0, viewWidth + spacing,
                    0, (viewWidth * 2) + (spacing * 2),
                    0, (viewWidth * 3) + (spacing * 3));
        } else {
            animateMenu(0, -(viewWidth + spacing),
                    0, -((viewWidth * 2) + (spacing * 2)),
                    0, -((viewWidth * 3) + (spacing * 3)));
        }
    }
    
    private void closeMenu() {
        float endX1, endX2, endX3;
        if (position == FloatPosition.LEFT) {
            endX1 = viewWidth + spacing;
            endX2 = (viewWidth * 2) + (spacing * 2);
            endX3 = (viewWidth * 3) + (spacing * 3);
        } else {
            endX1 = -(viewWidth + spacing);
            endX2 = -((viewWidth * 2) + (spacing * 2));
            endX3 = -((viewWidth * 3) + (spacing * 3));
        }
        
        ObjectAnimator anim1 = ObjectAnimator.ofFloat(btnClose, "translationX", endX1, 0);
        ObjectAnimator anim2 = ObjectAnimator.ofFloat(btnPause, "translationX", endX2, 0);
        ObjectAnimator anim3 = ObjectAnimator.ofFloat(btnStart, "translationX", endX3, 0);
        
        AnimatorSet set1 = new AnimatorSet();
        set1.setDuration(300).play(anim1);
        set1.start();
        
        AnimatorSet set2 = new AnimatorSet();
        set2.setDuration(300).play(anim2);
        set2.start();
        
        AnimatorSet set3 = new AnimatorSet();
        set3.setDuration(300).play(anim3);
        set3.addListener(new Animator.AnimatorListener() {
            @Override
            public void onAnimationEnd(@NonNull Animator animation) {
                switchToSmallFloat();
            }
            
            @Override public void onAnimationStart(@NonNull Animator animation) {}
            @Override public void onAnimationCancel(@NonNull Animator animation) {}
            @Override public void onAnimationRepeat(@NonNull Animator animation) {}
        });
        set3.start();
    }
    
    private void animateMenu(float start1, float end1, float start2, float end2, float start3, float end3) {
        ObjectAnimator anim1 = ObjectAnimator.ofFloat(btnClose, "translationX", start1, end1);
        ObjectAnimator anim2 = ObjectAnimator.ofFloat(btnPause, "translationX", start2, end2);
        ObjectAnimator anim3 = ObjectAnimator.ofFloat(btnStart, "translationX", start3, end3);
        
        AnimatorSet animatorSet = new AnimatorSet();
        animatorSet.setDuration(300).playTogether(anim1, anim2, anim3);
        animatorSet.start();
    }
    
    private void switchToSmallFloat() {
        layoutParams.width = smallFloatSize;
        layoutParams.height = smallFloatSize;
        
        if (position == FloatPosition.LEFT) {
            layoutParams.x = -edgeOffset;
        } else {
            layoutParams.x = deviceWidth - smallFloatSize + edgeOffset;
        }
        
        try {
            // 先移除大悬浮球
            if (floatViewBig.isAttachedToWindow()) {
                windowManager.removeView(floatViewBig);
            }
            
            // 再添加或更新小悬浮球
            if (floatViewSmall.isAttachedToWindow()) {
                windowManager.updateViewLayout(floatViewSmall, layoutParams);
            } else {
                windowManager.addView(floatViewSmall, layoutParams);
            }
        } catch (Exception ignored) {
            // 忽略窗口操作异常
        }
        
        isSmallFloat = true;
    }
    
    private void autoAlignToEdge() {
        ValueAnimator animator;
        if (position == FloatPosition.LEFT) {
            animator = ValueAnimator.ofInt(moveRawX, -edgeOffset);
        } else {
            animator = ValueAnimator.ofInt(moveRawX, deviceWidth - smallFloatSize + edgeOffset);
        }
        
        animator.setDuration(500);
        animator.setInterpolator(new BounceInterpolator());
        animator.addUpdateListener(animation -> {
            layoutParams.x = (int) animation.getAnimatedValue();
            windowManager.updateViewLayout(floatViewSmall, layoutParams);
        });
        animator.start();
    }
    
    // ==================== 触摸监听器 ====================
    
    private class FloatingOnTouchListener implements View.OnTouchListener {
        private boolean isMove = false;
        private int x;
        private int y;
        
        @Override
        public boolean onTouch(View view, MotionEvent event) {
            switch (event.getAction()) {
                case MotionEvent.ACTION_DOWN:
                    x = (int) event.getRawX();
                    y = (int) event.getRawY();
                    isMove = false;
                    break;
                    
                case MotionEvent.ACTION_MOVE:
                    int nowX = (int) event.getRawX();
                    int nowY = (int) event.getRawY();
                    int movedX = nowX - x;
                    int movedY = nowY - y;
                    x = nowX;
                    y = nowY;
                    
                    if (Math.abs(movedX) > 3 || Math.abs(movedY) > 3) {
                        isMove = true;
                    }
                    
                    layoutParams.x = layoutParams.x + movedX;
                    layoutParams.y = layoutParams.y + movedY;
                    windowManager.updateViewLayout(view, layoutParams);
                    break;
                    
                case MotionEvent.ACTION_UP:
                    moveRawX = (int) event.getRawX();
                    position = (layoutParams.x > deviceWidth / 2) ? FloatPosition.RIGHT : FloatPosition.LEFT;
                    
                    // 边界检查
                    if (layoutParams.y < 0) {
                        layoutParams.y = 0;
                    }
                    if (layoutParams.y >= (deviceHeight - view.getHeight())) {
                        layoutParams.y = deviceHeight - view.getHeight();
                    }
                    
                    // 判断是点击还是拖动
                    if (Math.abs(x - event.getRawX()) < 10 && Math.abs(y - event.getRawY()) < 10 && !isMove) {
                        // 点击，展开菜单
                        expandMenu(view);
                    } else {
                        // 拖动，自动对齐边缘
                        autoAlignToEdge();
                    }
                    isMove = false;
                    break;
            }
            return false;
        }
        
        private void expandMenu(View view) {
            layoutParams.width = view.getWidth() * 6 + spacing * 12;
            
            if (position == FloatPosition.LEFT) {
                layoutParams.x = -view.getWidth() * 3 + view.getWidth() / 2 - edgeOffset - spacing * 12 / 2;
            } else {
                layoutParams.x = deviceWidth - view.getWidth() * 7 / 2 + edgeOffset - spacing * 12 / 2;
            }
            
            try {
                // 先添加大悬浮球
                if (!floatViewBig.isAttachedToWindow()) {
                    windowManager.addView(floatViewBig, layoutParams);
                }
                showMenu();
                // 再移除小悬浮球
                if (floatViewSmall.isAttachedToWindow()) {
                    windowManager.removeView(floatViewSmall);
                }
                isSmallFloat = false;
            } catch (Exception e) {
                // 忽略窗口操作异常
            }
        }
    }
    
    // ==================== 工具方法 ====================
    
    private int dpToPx(int dp) {
        float density = context.getResources().getDisplayMetrics().density;
        return Math.round(dp * density);
    }
}
