package com.autogov.utils;

import android.content.Context;
import android.content.res.AssetManager;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.util.Base64;
import dalvik.system.DexClassLoader;
import java.lang.reflect.Constructor;
import java.lang.reflect.Method;
import java.lang.reflect.InvocationTargetException;
import java.util.HashMap;
import org.json.JSONArray;
import org.json.JSONObject;

// Used only by the in-process JNI dispatcher; no socket or network endpoint.
final class ScriptPlugin {
    private static final HashMap<Long,Object> handles = new HashMap<>();
    private static long next;
    private static synchronized long keep(Object value) { handles.put(++next,value); return next; }
    private static synchronized Object get(long id) {
        Object value=handles.get(id);
        if(value==null) throw new IllegalStateException("released plugin handle");
        return value;
    }
    private static synchronized void release(long id) {handles.remove(id);}
    private static final class Loader extends DexClassLoader {
        final String apk;
        Loader(String apk,String dir) {
            super(apk,dir,dir,ScriptPlugin.class.getClassLoader()); this.apk=apk;
        }
    }
    private static final class ObjectHandle {
        final Loader loader; final Object value;
        ObjectHandle(Loader loader,Object value){this.loader=loader;this.value=value;}
    }
    private static Object[] args(JSONArray input,Class<?>[] types,Loader loader) throws Exception {
        Object[] values=new Object[types.length];
        for(int i=0;i<types.length;i++){
            JSONObject a=input.getJSONObject(i);
            switch(a.getString("t")){
            case "int":types[i]=int.class;values[i]=a.getInt("v");break;
            case "long":types[i]=long.class;values[i]=Long.valueOf(a.getString("v"));break;
            case "float":types[i]=float.class;values[i]=(float)a.getDouble("v");break;
            case "double":types[i]=double.class;values[i]=a.getDouble("v");break;
            case "boolean":types[i]=boolean.class;values[i]=a.getBoolean("v");break;
            case "string":types[i]=String.class;values[i]=a.getString("v");break;
            case "bytes":types[i]=byte[].class;values[i]=Base64.decode(a.getString("v"),Base64.DEFAULT);break;
            case "bitmap":{
                byte[] image=Base64.decode(a.getString("v"),Base64.DEFAULT);
                values[i]=BitmapFactory.decodeByteArray(image,0,image.length);
                if(values[i]==null) throw new IllegalArgumentException("invalid bitmap");
                types[i]=Bitmap.class;break;
            }
            case "context":types[i]=Context.class;values[i]=Utils.ctx();break;
            case "assets":{
                types[i]=AssetManager.class;
                AssetManager assets=AssetManager.class.getConstructor().newInstance();
                int cookie=(int)AssetManager.class.getMethod("addAssetPath",String.class).invoke(assets,loader.apk);
                if(cookie==0){assets.close();throw new IllegalArgumentException("invalid APK assets");}
                values[i]=assets;break;
            }
            case "null":types[i]=Object.class;break;
            default:throw new IllegalArgumentException("invalid plugin argument type");
            }
        }
        return values;
    }
    static String exchange(String json) {
        try {
            JSONObject q=new JSONObject(json);
            String op=q.getString("op");
            if(op.equals("load")){
                return "ok "+keep(new Loader(q.getString("apk"),q.getString("dir")));
            }
            long id=q.getLong("id");
            if(op.equals("release")){release(id);return "ok";}
            JSONArray a=q.getJSONArray("args");
            Class<?>[] types=new Class<?>[a.length()];
            if(op.equals("new")){
                Loader loader=(Loader)get(id);
                Class<?> cls=loader.loadClass(q.getString("name"));
                Object[] values=args(a,types,loader);
                Constructor<?> ctor=cls.getConstructor(types);
                return "ok "+keep(new ObjectHandle(loader,ctor.newInstance(values)));
            }
            ObjectHandle instance=(ObjectHandle)get(id);
            Object[] values=args(a,types,instance.loader);
            Method method=instance.value.getClass().getMethod(q.getString("name"),types);
            Object result=method.invoke(instance.value,values);
            JSONObject response=new JSONObject();
            response.put("t",method.getReturnType().getName());
            response.put("v",result==null?JSONObject.NULL:String.valueOf(result));
            return "ok "+response;
        } catch(Exception | LinkageError failure){
            Throwable cause=failure instanceof InvocationTargetException && failure.getCause()!=null?failure.getCause():failure;
            return "err "+cause;
        }
    }
}
