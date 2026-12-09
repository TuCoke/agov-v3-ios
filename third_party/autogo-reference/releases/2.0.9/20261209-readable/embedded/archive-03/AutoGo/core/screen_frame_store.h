// Included once, in jni_.c. JNI locals never escape a native call.
// One Image (or legacy Bitmap) per display, never a borrowed naked pixel pointer.
#include "screen_frame.h"
#include <pthread.h>
#include <limits.h>
extern int get_jni_env(JNIEnv **);
typedef struct AGSlot {int id,bitmap,bad; uint64_t sequence,bad_sequence; jobject image; struct AGSlot *next;} AGSlot;
typedef struct { pthread_mutex_t mutex; AGSlot *head; } AGBucket;
static AGBucket buckets[16]; static pthread_once_t buckets_once=PTHREAD_ONCE_INIT;
static uint64_t frame_sequence;
static void init_buckets(void){for(int i=0;i<16;i++) pthread_mutex_init(&buckets[i].mutex,NULL);}
static AGBucket *bucket(int id){pthread_once(&buckets_once,init_buckets);return &buckets[(unsigned)id%16];}
static AGSlot **slot_at(AGBucket *b,int id){AGSlot **s=&b->head;while(*s && (*s)->id!=id)s=&(*s)->next;return s;}
static int failed(JNIEnv *e){if(!(*e)->ExceptionCheck(e))return 0; (*e)->ExceptionClear(e);return 1;}
static void release_image(JNIEnv *e,jobject image,int bitmap){
    if(!bitmap){(*e)->CallVoidMethod(e,image,closeMethod);failed(e);}
    else if(recycleMethod){(*e)->CallVoidMethod(e,image,recycleMethod);failed(e);}
}
static void publish_frame(JNIEnv *e,int id,jobject image,int bitmap){
    jobject g=(*e)->NewGlobalRef(e,image);if(!g){failed(e);release_image(e,image,bitmap);return;}
    AGBucket *b=bucket(id);pthread_mutex_lock(&b->mutex);
    AGSlot **at=slot_at(b,id),*s=*at;
    if(!s){s=calloc(1,sizeof(*s));if(s){s->id=id;*at=s;}}
    jobject old=NULL;int old_bitmap=0;
    if(s){old=s->image;old_bitmap=s->bitmap;s->image=g;s->bitmap=bitmap;s->sequence=__atomic_add_fetch(&frame_sequence,1,__ATOMIC_RELAXED);}
    pthread_mutex_unlock(&b->mutex);
    if(!s){release_image(e,g,bitmap);(*e)->DeleteGlobalRef(e,g);}
    if(old){release_image(e,old,old_bitmap);(*e)->DeleteGlobalRef(e,old);}
}
JNIEXPORT void JNICALL Java_com_autogo_GoJni_ReleaseCaptureFrame(JNIEnv *e,jclass c,jint id){
    AGBucket *b=bucket(id);pthread_mutex_lock(&b->mutex);AGSlot **at=slot_at(b,id),*s=*at;
    if(s)*at=s->next;
    pthread_mutex_unlock(&b->mutex);
    if(s){release_image(e,s->image,s->bitmap);(*e)->DeleteGlobalRef(e,s->image);free(s);}
    // Outside the native lock: Go readers acquire their own cache lock first.
    DropScreenCache(id);
}
int ag_frame_ready(int id){
    AGBucket *b=bucket(id);pthread_mutex_lock(&b->mutex);int ok=*slot_at(b,id)!=NULL;pthread_mutex_unlock(&b->mutex);return ok;
}
static int copy_plane(JNIEnv *e,jobject image,unsigned char *dst,int w,int h){
    jobjectArray planes=(*e)->CallObjectMethod(e,image,getPlanesMethod);
    if(failed(e)||!planes||(*e)->GetArrayLength(e,planes)<1)return 0;
    jobject plane=(*e)->GetObjectArrayElement(e,planes,0);if(failed(e)||!plane)return 0;
    jobject buf=(*e)->CallObjectMethod(e,plane,getBufferMethod);if(failed(e)||!buf)return 0;
    jint stride=(*e)->CallIntMethod(e,plane,getRowStrideMethod);if(failed(e))return 0;
    jint pixel=(*e)->CallIntMethod(e,plane,getPixelStrideMethod);if(failed(e))return 0;
    jint n=(*e)->CallIntMethod(e,buf,remainingMethod);if(failed(e))return 0;
    jint pos=(*e)->CallIntMethod(e,buf,positionMethod);if(failed(e))return 0;
    size_t row=(size_t)w*4;
    if(pixel!=4||stride<(int)row||pos<0||n<0||(int64_t)(h-1)*stride+row>(uint64_t)n)return 0;
    unsigned char *addr=(*e)->GetDirectBufferAddress(e,buf);
    if(addr && (*e)->GetDirectBufferCapacity(e,buf)>=(int64_t)pos+n){
        addr+=pos;
        if(stride==(int)row)memcpy(dst,addr,row*h);
        else for(int y=0;y<h;y++)memcpy(dst+row*y,addr+(size_t)stride*y,row);
    }else{
        // Keep the stored buffer's position intact if a read is retried.
        jobject dup=(*e)->CallObjectMethod(e,buf,duplicateMethod);if(failed(e)||!dup)return 0;
        jbyteArray bytes=(*e)->NewByteArray(e,n);if(!bytes)return 0;
        (*e)->CallObjectMethod(e,dup,getMethod,bytes,0,n);if(failed(e))return 0;
        for(int y=0;y<h;y++){(*e)->GetByteArrayRegion(e,bytes,y*stride,(jsize)row,(jbyte*)(dst+row*y));if(failed(e))return 0;}
    }
    return 1;
}
static int copy_bitmap(JNIEnv *e,jobject bm,unsigned char *dst,int w,int h){
    jintArray arr=(*e)->NewIntArray(e,w*h);if(!arr)return 0;
    (*e)->CallVoidMethod(e,bm,getPixelsMethod,arr,0,w,0,0,w,h);if(failed(e))return 0;
    jint *v=(*e)->GetIntArrayElements(e,arr,NULL);if(!v)return 0;
    for(int i=0;i<w*h;i++){uint32_t c=(uint32_t)v[i];dst[4*i]=c>>16;dst[4*i+1]=c>>8;dst[4*i+2]=c;dst[4*i+3]=c>>24;}
    (*e)->ReleaseIntArrayElements(e,arr,v,JNI_ABORT);return 1;
}
int ag_pull_frame(int id,uint64_t seen,AGFrameInfo *info,unsigned char *dst,int w,int h){
    AGBucket *b=bucket(id);pthread_mutex_lock(&b->mutex);AGSlot *s=*slot_at(b,id);int status=AG_ABSENT;
    if(!s)goto done;
    if(seen==s->sequence){status=AG_UNCHANGED;goto done;}
    if(s->bad_sequence==s->sequence){status=AG_BAD_ALPHA;goto done;}
    JNIEnv *e=NULL;get_jni_env(&e);status=AG_FAILED;
    if(!e||(*e)->PushLocalFrame(e,12)<0){if(e)failed(e);goto done;}
    int width=(*e)->CallIntMethod(e,s->image,s->bitmap?getWidthMethod:getWidthMethod_Image);
    if(failed(e))goto pop;
    int height=(*e)->CallIntMethod(e,s->image,s->bitmap?getHeightMethod:getHeightMethod_Image);
    if(failed(e)||width<=0||height<=0||(int64_t)width*height>INT_MAX/4)goto pop;
    info->width=width;info->height=height;info->sequence=s->sequence;
    if(!dst||w!=width||h!=height){status=AG_SIZE;goto pop;}
    if(!(s->bitmap?copy_bitmap(e,s->image,dst,w,h):copy_plane(e,s->image,dst,w,h)))goto pop;
    if(id==0 && w>11 && h>11 && !dst[(10*(size_t)w+10)*4+3]){
        s->bad_sequence=s->sequence;status=AG_BAD_ALPHA;
        if(++s->bad>=3){s->bad=0;status=AG_RESTART;}goto pop;
    }
    s->bad=0;status=AG_NEW;
pop:
    failed(e);(*e)->PopLocalFrame(e,NULL);
done:
    pthread_mutex_unlock(&b->mutex);return status;
}
JNIEXPORT void JNICALL Java_com_autogo_GoJni_ProcessImageReader(JNIEnv *e,jobject c,jint id,jobject reader){
    if(!reader)return;
    jobject im=(*e)->CallObjectMethod(e,reader,acquireLatestImageMethod);
    if(!failed(e)&&im){publish_frame(e,id,im,0);(*e)->DeleteLocalRef(e,im);}
}
JNIEXPORT void JNICALL Java_com_autogo_GoJni_ProcessBitmap(JNIEnv *e,jobject c,jint id,jobject bitmap){
    if(bitmap)publish_frame(e,id,bitmap,1);
}
