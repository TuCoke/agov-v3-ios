importClass(android.view.WindowManager);
importClass(android.view.Gravity);
importClass(android.view.View);
importClass(android.graphics.PixelFormat);
importClass(android.os.Handler);
importClass(android.os.Looper);

var run = true;

new java.lang.Thread(new java.lang.Runnable({
    run: function () {
        var appContext = context.getApplicationContext();
        if (appContext == null) {
            appContext = context;
        }
        var handler = new Handler(Looper.getMainLooper());
        handler.post(new java.lang.Runnable({
            run: function () {
                try {
                    var windowManager = appContext.getSystemService("window");
                    var view = new View(appContext);
                    var params = new WindowManager.LayoutParams();

                    params.width = 1;
                    params.height = 1;
                    params.type = WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY;
                    params.flags = WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE | WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE;
                    params.format = PixelFormat.TRANSLUCENT;
                    params.gravity = Gravity.TOP | Gravity.START;
                    params.x = 0;
                    params.y = 200;

                    windowManager.addView(view, params);

                    var small = false;
                    var refresh = new java.lang.Runnable({
                        run: function () {
                            try {
                                var size = small ? 2 : 1;
                                params.width = size;
                                params.height = size;
                                small = !small;
                                windowManager.updateViewLayout(view, params);
                                handler.postDelayed(this, 500);
                            } catch (e) {
                            }
                        }
                    });
                    handler.postDelayed(refresh, 500);
                } catch (e) {
                }
            }
        }));
    }
})).start();
