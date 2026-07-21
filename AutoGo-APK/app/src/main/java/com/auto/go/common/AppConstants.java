package com.auto.go.common;

/**
 * 应用常量定义
 */
public final class AppConstants {
    
    private AppConstants() {
        // 防止实例化
    }
    
    // ==================== 通知相关 ====================
    
    /** 通知渠道ID */
    public static final String NOTIFICATION_CHANNEL_ID = "AutoGoForegroundService";
    
    /** 通知ID */
    public static final int NOTIFICATION_ID = 1001;

    /** HTTP 控制服务端口 */
    public static final int HTTP_CONTROL_PORT = 8989;
    
    // ==================== 请求码 ====================
    
    public static final int REQUEST_OVERLAY_PERMISSION = 1001;
    
    // ==================== Meta Data ====================
    
    /** 自动运行Meta Key */
    public static final String META_AUTORUN = "com.autogo.AUTORUN";
}
