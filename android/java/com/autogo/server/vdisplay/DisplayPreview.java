package com.autogo.server.vdisplay;

import android.content.Context;
import android.graphics.*;
import android.hardware.display.DisplayManager;
import android.os.*;
import android.view.*;
import android.widget.*;
import dev.agov.compat.DisplayMirror;
import java.io.*;
import java.nio.charset.StandardCharsets;

/** One primary-display window bound to one script-owned secondary display. */
public final class DisplayPreview implements TextureView.SurfaceTextureListener {
    private final int id;
    private final WindowManager wm;
    private final WindowManager.LayoutParams params;
    private final LinearLayout root;
    private final TextureView picture;
    private final TextView title;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private final Display source;
    private int x=50, y=150, width=300, height=533, finger=-1, lastX, lastY;
    private int sourceWidth, sourceHeight;
    private boolean full, small, rotated, ready;
    private Surface surface;
    private AutoCloseable mirror;
    private PreviewGeometry geometry;

    public DisplayPreview(Context context, int id) {
        this.id=id;
        source=((DisplayManager)context.getSystemService(Context.DISPLAY_SERVICE)).getDisplay(id);
        if(id<=0 || source==null) throw new IllegalArgumentException("Missing source display "+id);
        wm=(WindowManager)context.getSystemService(Context.WINDOW_SERVICE);
        root=new LinearLayout(context);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setBackgroundColor(0xff000000);
        LinearLayout bar=new LinearLayout(context);
        bar.setBackgroundColor(0xffeeeeee);
        root.addView(bar,-1,64);
        title=new TextView(context);
        title.setTextColor(0xff222222);
        title.setSingleLine();
        title.setGravity(Gravity.CENTER_VERTICAL);
        bar.addView(title,new LinearLayout.LayoutParams(0,-1,1));
        title.setOnTouchListener(new View.OnTouchListener(){
            float dx,dy;
            public boolean onTouch(View v,MotionEvent e){
                if(full)return false;
                if(e.getActionMasked()==MotionEvent.ACTION_DOWN){dx=e.getRawX()-params.x;dy=e.getRawY()-params.y;}
                if(e.getActionMasked()==MotionEvent.ACTION_MOVE){x=Math.round(e.getRawX()-dx);y=Math.round(e.getRawY()-dy);layout();}
                return true;
            }
        });
        button(bar,"↻",()->{rotated=!rotated;layout();});
        button(bar,"⛶",()->{full=!full;small=false;exclusive();layout();});
        button(bar,"−",()->{small=!small;full=false;exclusive();layout();});
        picture=new TextureView(context);
        picture.setSurfaceTextureListener(this);
        picture.setOnTouchListener((v,e)->touch(e));
        root.addView(picture,-1,-1);
        params=new WindowManager.LayoutParams(300,597,WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY,
            WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE|WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL,
            PixelFormat.TRANSLUCENT);
        params.gravity=Gravity.TOP|Gravity.LEFT;
        params.setTitle("AGOV Preview "+id);
        params.packageName="com.android.shell";
    }
    private void button(LinearLayout bar,String label,Runnable action){
        TextView b=new TextView(root.getContext());
        b.setText(label);b.setTextColor(0xff222222);b.setGravity(Gravity.CENTER);
        b.setOnClickListener(v->action.run());bar.addView(b,48,-1);
    }
    public void start(){
        wm.addView(root,params);layout();
        new Thread(()->{
            try(DataInputStream in=new DataInputStream(new BufferedInputStream(System.in))){
                while(true){
                    int op=in.readInt();
                    if(op==-2){boolean visible=in.readBoolean();ui.post(()->setPreviewVisible(visible));}
                    else if(op==-3){
                        int percent=in.readInt();
                        ui.post(()->{cancelTouch();small=percent<10;full=percent>=100;
                            if(!small && !full){width=Math.max(1,sourceWidth*percent/100);height=Math.max(1,sourceHeight*percent/100);}
                            exclusive();layout();});
                    }else if(op==-1){
                        int len=in.readInt();if(len<0||len>65536) throw new IOException("Invalid title length");
                        byte[] buf=new byte[len];in.readFully(buf);
                        String name=new String(buf,StandardCharsets.UTF_8);
                        int nx=in.readInt(),ny=in.readInt(),w=in.readInt(),h=in.readInt(),r=in.readInt();
                        ui.post(()->{title.setText(name+" "+sourceWidth+"×"+sourceHeight);x=nx;y=ny;
                            if(w>0)width=w;else width=Math.max(1,sourceWidth/2);if(h>0)height=h;else height=Math.max(1,sourceHeight/2);layout();});
                    }else throw new IOException("Unsupported preview command "+op);
                }
            }catch(EOFException end){ui.post(()->System.exit(0));}
             catch(IOException err){err.printStackTrace();ui.post(()->System.exit(1));}
        },"preview-controls").start();
    }
    private void setPreviewVisible(boolean visible) {
        cancelTouch();
        // Keep the TextureView attached so a sibling's fullscreen toggle
        // cannot recreate this display's mirror at the thumbnail dimensions.
        params.alpha = visible ? 1f : 0f;
        if (visible) params.flags &= ~WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE;
        else params.flags |= WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE;
        wm.updateViewLayout(root, params);
    }
    private void exclusive(){System.out.println("preview-exclusive "+(full?1:0));}
    private void layout(){
        Point p=new Point();wm.getDefaultDisplay().getSize(p);
        int w=full?p.x:Math.min(rotated?height:width,p.x);
        int h=small?64:full?p.y:Math.min(64+(rotated?width:height),p.y);
        params.x=full?0:Math.min(Math.max(0,x),Math.max(0,p.x-w));
        params.y=full?0:Math.min(Math.max(0,y),Math.max(0,p.y-h));
        params.width=w;params.height=h;
        picture.setVisibility(small?View.GONE:View.VISIBLE);
        wm.updateViewLayout(root,params);transform();
    }
    private void transform(){
        int w=picture.getWidth(),h=picture.getHeight();
        if(w<1 || h<1 || sourceWidth<1 || sourceHeight<1)return;
        geometry=new PreviewGeometry(sourceWidth,sourceHeight,w,h,rotated);
        Matrix m=new Matrix();m.setPolyToPoly(new float[]{0,0,w,0,0,h},0,geometry.corners(),0,3);
        picture.setTransform(m);
    }
    private boolean touch(MotionEvent e){
        int a=e.getActionMasked();
        if(geometry==null)return true;
        if(a==MotionEvent.ACTION_DOWN){cancelTouch();if(!geometry.contains(e.getX(),e.getY()))return true;finger=e.getPointerId(0);}
        if(finger<0)return true;
        int i=e.findPointerIndex(finger);
        if(i<0||a==MotionEvent.ACTION_CANCEL){cancelTouch();return true;}
        if(a==MotionEvent.ACTION_POINTER_UP && e.getPointerId(e.getActionIndex())==finger)a=MotionEvent.ACTION_UP;
        if(a==MotionEvent.ACTION_DOWN||a==MotionEvent.ACTION_UP||a==MotionEvent.ACTION_MOVE){
            int[] xy=geometry.source(e.getX(i),e.getY(i));lastX=xy[0];lastY=xy[1];
            pointer(a);if(a==MotionEvent.ACTION_UP)finger=-1;
        }
        return true;
    }
    private void pointer(int a){System.out.println("pointer "+a+" "+lastX+" "+lastY);}
    private void cancelTouch(){if(finger>=0){pointer(MotionEvent.ACTION_CANCEL);finger=-1;}}
    public void onSurfaceTextureAvailable(SurfaceTexture texture,int w,int h){
        try{
            Point size=new Point();source.getRealSize(size);sourceWidth=size.x;sourceHeight=size.y;
            Class<?> dm=Class.forName("android.hardware.display.DisplayManagerGlobal");
            Object info=dm.getMethod("getDisplayInfo",int.class).invoke(dm.getMethod("getInstance").invoke(null),id);
            int stack=info.getClass().getField("layerStack").getInt(info);
            if(stack<=0)throw new IllegalStateException("Invalid secondary layer stack "+stack);
            texture.setDefaultBufferSize(sourceWidth,sourceHeight);surface=new Surface(texture);
            mirror=DisplayMirror.attach(id,sourceWidth,sourceHeight,stack,new Rect(0,0,sourceWidth,sourceHeight),surface);
            transform();if(!ready){ready=true;System.out.println("AGOV_NATIVE_BACKEND_READY");}
        }catch(Exception err){err.printStackTrace();System.exit(1);}
    }
    public void onSurfaceTextureSizeChanged(SurfaceTexture t,int w,int h){t.setDefaultBufferSize(sourceWidth,sourceHeight);transform();}
    public void onSurfaceTextureUpdated(SurfaceTexture t){}
    public boolean onSurfaceTextureDestroyed(SurfaceTexture t){
        cancelTouch();try{if(mirror!=null)mirror.close();}catch(Exception e){e.printStackTrace();}
        finally{mirror=null;if(surface!=null)surface.release();surface=null;geometry=null;}return true;
    }
}
