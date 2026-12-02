import android.os.SystemClock;
import android.view.InputEvent;
import android.view.KeyEvent;
import android.view.MotionEvent;
import java.lang.reflect.Method;
import java.lang.reflect.Field;

// Exercise Android event construction while deterministically rejecting selected requests.
public final class RejectedInput {
    private static int reject = -1, events;
    private static long keyStart;
    private static final Class<?> BRIDGE;
    static {
        try { BRIDGE = Class.forName("com.autogov.utils.Utils"); }
        catch (Exception e) { throw new ExceptionInInitializerError(e); }
    }
    public static boolean receive(InputEvent e, int mode) {
        events++;
        if (e instanceof KeyEvent) {
            KeyEvent key = (KeyEvent)e;
            if (key.getAction() == KeyEvent.ACTION_DOWN) keyStart = key.getDownTime();
            else require(key.getDownTime()==keyStart && key.getEventTime()>keyStart);
            return key.getAction()!=reject;
        }
        return ((MotionEvent)e).getActionMasked()!=reject;
    }
    private static void require(boolean ok) { if (!ok) throw new AssertionError("event "+events); }
    public static void main(String[] args) throws Exception {
        Field inject = BRIDGE.getDeclaredField("injectMethod");
        inject.setAccessible(true);
        inject.set(null,RejectedInput.class.getMethod("receive",InputEvent.class,int.class));
        Method handle = BRIDGE.getDeclaredMethod("handle",String.class);
        handle.setAccessible(true);
        reject=0;
        require(!"ok".equals(handle.invoke(null,"t 20 20")) && events==1);
        require(!"ok".equals(handle.invoke(null,"s 20 20 60 60 100")) && events==2);
        require(!"ok".equals(handle.invoke(null,"k 62")) && events==3);
        reject=-1;
        require("ok".equals(handle.invoke(null,"kd 62")));
        SystemClock.sleep(20);
        reject=1;
        require(!"ok".equals(handle.invoke(null,"ku 62")));
        reject=-1;
        require("ok".equals(handle.invoke(null,"ku 62")));
        require(!"ok".equals(handle.invoke(null,"ku 62")) && events==6);
        require("ok".equals(handle.invoke(null,"d 20 20 0")));
        require(!"ok".equals(handle.invoke(null,"t 30 30")) && events==7);
        reject=2;
        require(!"ok".equals(handle.invoke(null,"m 60 60 0")));
        Field points=BRIDGE.getDeclaredField("ptsC");
        points.setAccessible(true);
        MotionEvent.PointerCoords point=(MotionEvent.PointerCoords)((java.util.List<?>)points.get(null)).get(0);
        require(point.x==20 && point.y==20);
        reject=-1;
        require("ok".equals(handle.invoke(null,"u 20 20 0")));
        new java.io.PrintStream(new java.io.FileOutputStream(java.io.FileDescriptor.out)).println("PASS rejected input recovery");
    }
}
