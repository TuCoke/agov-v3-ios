import java.lang.reflect.Method;
public class Query {
 public static void main(String[] args) throws Exception {
   Method method=Class.forName("com.autogo.GoJni").getDeclaredMethod("getTopPackageOnDisplay",int.class);
   method.setAccessible(true);
   for (int id : new int[]{0,100000}) System.out.println("display="+id+" package="+method.invoke(null,id));
 }
}
