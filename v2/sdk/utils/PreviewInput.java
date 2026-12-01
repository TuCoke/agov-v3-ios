package com.autogov.utils;

import android.os.SystemClock;
import android.view.MotionEvent;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.lang.reflect.Method;

// Private pipe owned by the SDK process. One previously selected secondary
// display per lifetime, including cancellation when the parent closes stdin.
public final class PreviewInput {
 public static void main(String[] args) throws Exception {
  int display=Integer.parseInt(args[0]);
  if(display<=0)throw new IllegalArgumentException("secondary display required");
  Utils.initInjector();
  Method set=MotionEvent.class.getMethod("setDisplayId",int.class);
  Method get=MotionEvent.class.getMethod("getDisplayId");
  long downTime=0;
  int x=0,y=0;
  try(BufferedReader in=new BufferedReader(new InputStreamReader(System.in))) {
   System.out.println("ready");
   for(String line;(line=in.readLine())!=null;) {
    String[] fields=line.split(" ");
    int action=Integer.parseInt(fields[0]);
    x=Integer.parseInt(fields[1]); y=Integer.parseInt(fields[2]);
    if(action<0 || action>3 || ((action==0)!=(downTime==0)))throw new IllegalStateException("invalid pointer sequence");
    if(action==0)downTime=SystemClock.uptimeMillis();
    if(!Utils.injectVirtualEvent(set,get,display,downTime,action,x,y))throw new IllegalStateException("display injection rejected");
    if(action==1 || action==3)downTime=0;
    System.out.println("ok");
   }
  } finally {
   if(downTime!=0)Utils.injectVirtualEvent(set,get,display,downTime,3,x,y);
  }
 }
}
