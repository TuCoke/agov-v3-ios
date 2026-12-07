#include "native_frames.h"
#include <pthread.h>
#include <stdlib.h>
#include <string.h>
#include <limits.h>

// AutoGo's latest Image + sequence + stride-aware pull, adapted to this JNI
// bridge. References own the Image; no raw borrowed pixel address is retained.
typedef struct Slot { int id,bad; uint64_t sequence,bad_sequence; jobject image; struct Slot *next; } Slot;
typedef struct { pthread_mutex_t mutex; Slot *head; } Bucket;
static Bucket buckets[16];
static JavaVM *frames_vm;
static jclass utils;
static jclass native_frames;
static jmethodID cooldown;
static jmethodID prepare,close_image,get_planes,get_width,get_height;
static jmethodID get_buffer,get_stride,get_pixel,remaining,position,duplicate,get_bytes;
static uint64_t sequence;
static int failed(JNIEnv *e){if(!(*e)->ExceptionCheck(e))return 0;(*e)->ExceptionClear(e);return 1;}
static int env_get(JNIEnv **e){jint s=(*frames_vm)->GetEnv(frames_vm,(void**)e,JNI_VERSION_1_6);if(s==JNI_OK)return 0;if(s==JNI_EDETACHED&&(*frames_vm)->AttachCurrentThread(frames_vm,e,NULL)==JNI_OK)return 1;return -1;}
static Bucket *bucket(int id){return &buckets[(unsigned)id%16];}
static Slot **slot_at(Bucket *b,int id){Slot **s=&b->head;while(*s&&(*s)->id!=id)s=&(*s)->next;return s;}
static void dispose(JNIEnv *e,jobject image){if(image){(*e)->CallVoidMethod(e,image,close_image);failed(e);(*e)->DeleteGlobalRef(e,image);}}
int agov_frames_init(JavaVM *vm,JNIEnv *e){
 frames_vm=vm;for(int i=0;i<16;i++)pthread_mutex_init(&buckets[i].mutex,NULL);
 jclass c=(*e)->FindClass(e,"com/autogov/utils/Utils");if(!c)return 0;
 utils=(*e)->NewGlobalRef(e,c);prepare=(*e)->GetStaticMethodID(e,c,"prepareNativeFrame","(I)Z");(*e)->DeleteLocalRef(e,c);
 c=(*e)->FindClass(e,"android/media/Image");if(!c)return 0;
 close_image=(*e)->GetMethodID(e,c,"close","()V");get_planes=(*e)->GetMethodID(e,c,"getPlanes","()[Landroid/media/Image$Plane;");get_width=(*e)->GetMethodID(e,c,"getWidth","()I");get_height=(*e)->GetMethodID(e,c,"getHeight","()I");(*e)->DeleteLocalRef(e,c);
 c=(*e)->FindClass(e,"android/media/Image$Plane");if(!c)return 0;
 get_buffer=(*e)->GetMethodID(e,c,"getBuffer","()Ljava/nio/ByteBuffer;");get_stride=(*e)->GetMethodID(e,c,"getRowStride","()I");get_pixel=(*e)->GetMethodID(e,c,"getPixelStride","()I");(*e)->DeleteLocalRef(e,c);
 c=(*e)->FindClass(e,"java/nio/ByteBuffer");if(!c)return 0;
 remaining=(*e)->GetMethodID(e,c,"remaining","()I");position=(*e)->GetMethodID(e,c,"position","()I");duplicate=(*e)->GetMethodID(e,c,"duplicate","()Ljava/nio/ByteBuffer;");get_bytes=(*e)->GetMethodID(e,c,"get","([BII)Ljava/nio/ByteBuffer;");(*e)->DeleteLocalRef(e,c);
 if(failed(e)||!utils||!prepare||!close_image||!get_planes||!get_buffer||!get_width||!get_height||!get_stride||!get_pixel||!remaining||!position||!duplicate||!get_bytes)return 0;
 c=(*e)->FindClass(e,"com/autogov/utils/NativeFrames");if(!c)return 0;
 native_frames=(*e)->NewGlobalRef(e,c);cooldown=(*e)->GetStaticMethodID(e,c,"coolDown","()V");
 jmethodID enable=(*e)->GetStaticMethodID(e,c,"enable","()V");if(!enable||!cooldown||!native_frames)return 0;(*e)->CallStaticVoidMethod(e,c,enable);(*e)->DeleteLocalRef(e,c);return !failed(e);
}
void agov_frame_cooldown(void){if(!frames_vm)return;JNIEnv *e;int attach=env_get(&e);if(attach<0)return;(*e)->CallStaticVoidMethod(e,native_frames,cooldown);failed(e);if(attach)(*frames_vm)->DetachCurrentThread(frames_vm);}
int agov_frame_prepare(int id){if(!frames_vm||id<0)return 0;JNIEnv *e;int attach=env_get(&e);if(attach<0)return 0;int ok=(*e)->CallStaticBooleanMethod(e,utils,prepare,id)==JNI_TRUE;if(failed(e))ok=0;if(attach)(*frames_vm)->DetachCurrentThread(frames_vm);return ok;}
JNIEXPORT void JNICALL Java_com_autogov_utils_NativeFrames_publish(JNIEnv *e,jclass c,jint id,jobject image){
 if(!image)return;if(id<0){(*e)->CallVoidMethod(e,image,close_image);failed(e);return;}
 jobject ref=(*e)->NewGlobalRef(e,image);if(!ref){failed(e);(*e)->CallVoidMethod(e,image,close_image);failed(e);return;}
 Bucket *b=bucket(id);pthread_mutex_lock(&b->mutex);Slot **at=slot_at(b,id),*s=*at;
 if(!s){s=calloc(1,sizeof(*s));if(s){s->id=id;*at=s;}}
 jobject old=NULL;if(s){old=s->image;s->image=ref;s->sequence=__atomic_add_fetch(&sequence,1,__ATOMIC_RELAXED);}
 pthread_mutex_unlock(&b->mutex);if(!s)dispose(e,ref);dispose(e,old);
}
JNIEXPORT void JNICALL Java_com_autogov_utils_NativeFrames_release(JNIEnv *e,jclass c,jint id){Bucket *b=bucket(id);pthread_mutex_lock(&b->mutex);Slot **at=slot_at(b,id),*s=*at;if(s)*at=s->next;pthread_mutex_unlock(&b->mutex);if(s){dispose(e,s->image);free(s);}}
static int copy_image(JNIEnv *e,jobject image,unsigned char *out,int w,int h){
 jobjectArray planes=(*e)->CallObjectMethod(e,image,get_planes);if(failed(e)||!planes||(*e)->GetArrayLength(e,planes)<1)return 0;
 jobject plane=(*e)->GetObjectArrayElement(e,planes,0);if(!plane)return 0;
 jobject buffer=(*e)->CallObjectMethod(e,plane,get_buffer);if(failed(e)||!buffer)return 0;
 int stride=(*e)->CallIntMethod(e,plane,get_stride),pixel=(*e)->CallIntMethod(e,plane,get_pixel);
 int n=(*e)->CallIntMethod(e,buffer,remaining),pos=(*e)->CallIntMethod(e,buffer,position);
 size_t row=(size_t)w*4;
 if(failed(e)||pixel!=4||stride<(int)row||pos<0||n<0||(uint64_t)(h-1)*stride+row>(uint64_t)n)return 0;
 unsigned char *p=(*e)->GetDirectBufferAddress(e,buffer);
 if(p&&(*e)->GetDirectBufferCapacity(e,buffer)>=(int64_t)pos+n){p+=pos;if(stride==(int)row)memcpy(out,p,row*h);else for(int y=0;y<h;y++)memcpy(out+row*y,p+(size_t)stride*y,row);}
 else {
  if(n>32*1024*1024)return 0;
  jobject dup=(*e)->CallObjectMethod(e,buffer,duplicate);if(failed(e)||!dup)return 0;
  jbyteArray bytes=(*e)->NewByteArray(e,n);if(!bytes)return 0;
  (*e)->CallObjectMethod(e,dup,get_bytes,bytes,0,n);if(failed(e))return 0;
  for(int y=0;y<h;y++){(*e)->GetByteArrayRegion(e,bytes,y*stride,(jsize)row,(jbyte*)(out+row*y));if(failed(e))return 0;}
 }
 return 1;
}
int agov_frame_pull(int id,uint64_t seen,AGNativeFrameInfo *info,unsigned char *dst,int w,int h){
 if(!frames_vm||id<0)return 0;JNIEnv *e;int attach=env_get(&e);if(attach<0)return 0;
 Bucket *b=bucket(id);pthread_mutex_lock(&b->mutex);Slot *s=*slot_at(b,id);int result=0;
 if(!s)goto done;if(s->sequence==seen){result=2;goto done;}if(s->bad_sequence==s->sequence)goto done;
 if((*e)->PushLocalFrame(e,10)<0){failed(e);goto done;}
 int width=(*e)->CallIntMethod(e,s->image,get_width),height=(*e)->CallIntMethod(e,s->image,get_height);
 if(failed(e)||width<=0||height<=0||(uint64_t)width*height*4>32*1024*1024-8)goto pop;
 info->width=width;info->height=height;info->sequence=s->sequence;
 if(!dst||w!=width||h!=height){result=3;goto pop;}
 if(copy_image(e,s->image,dst,w,h)){
  // Match the reference's invalid-alpha protection. A transparent main frame
  // must take the existing screenshot fallback rather than poison the cache.
  if(id!=0||w<=11||h<=11||dst[(10*(size_t)w+10)*4+3]){result=1;s->bad=0;}
  else {s->bad_sequence=s->sequence;if(++s->bad>=3)result=-1;}
 }
pop:failed(e);(*e)->PopLocalFrame(e,NULL);
done:pthread_mutex_unlock(&b->mutex);if(attach)(*frames_vm)->DetachCurrentThread(frames_vm);return result;
}
JNIEXPORT jbyteArray JNICALL Java_com_autogov_utils_NativeFrames_snapshot(JNIEnv *e,jclass c,jint id){
 AGNativeFrameInfo info;int status=agov_frame_pull(id,0,&info,NULL,0,0);if(status!=3)return NULL;
 size_t count=(size_t)info.width*info.height*4;unsigned char *pixels=malloc(count);if(!pixels)return NULL;
 status=agov_frame_pull(id,0,&info,pixels,info.width,info.height);jbyteArray result=NULL;
 if(status==1){result=(*e)->NewByteArray(e,(jsize)count+8);if(result){unsigned char header[8];for(int i=0;i<4;i++){header[i]=(unsigned)info.width>>(8*i);header[i+4]=(unsigned)info.height>>(8*i);}(*e)->SetByteArrayRegion(e,result,0,8,(jbyte*)header);(*e)->SetByteArrayRegion(e,result,8,count,(jbyte*)pixels);}}
 free(pixels);return result;
}
