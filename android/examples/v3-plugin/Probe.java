package fixture;
import android.content.Context;
import android.content.res.AssetManager;
import android.graphics.Bitmap;
public final class Probe {
    private final int seed;
    public Probe(int seed){this.seed=seed;}
    public int add(int n){return seed+n;}
    public long echo(long n){return n;}
    public boolean truth(boolean v){return v;}
    public float number(float n){return n;}
    public double number(double n){return n;}
    public String text(String s){return s;}
    public void nothing(){}
    public int bytes(byte[] data){return data.length;}
    public boolean context(Context ctx){return ctx!=null;}
    public String asset(AssetManager assets) throws Exception {try(java.io.InputStream in=assets.open("probe.txt")){return String.valueOf((char)in.read());}}
    public int width(Bitmap img){return img.getWidth();}
}
