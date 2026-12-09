package android.graphics;

import android.os.Parcel;
import android.os.Parcelable;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public class GraphicBuffer implements Parcelable {
    public static final Parcelable.Creator<GraphicBuffer> CREATOR = new Parcelable.Creator<GraphicBuffer>() { // from class: android.graphics.GraphicBuffer.1
        /* JADX WARN: Can't rename method to resolve collision */
        @Override // android.os.Parcelable.Creator
        public GraphicBuffer createFromParcel(Parcel parcel) {
            return new GraphicBuffer(parcel);
        }

        /* JADX WARN: Can't rename method to resolve collision */
        @Override // android.os.Parcelable.Creator
        public GraphicBuffer[] newArray(int i) {
            return new GraphicBuffer[i];
        }
    };

    public static GraphicBuffer createFromExisting(int i, int i2, int i3, int i4, long j) {
        return null;
    }

    public static GraphicBuffer screenshot(int i, int i2, int i3, int i4) {
        return null;
    }

    @Override // android.os.Parcelable
    public int describeContents() {
        return 0;
    }

    @Override // android.os.Parcelable
    public void writeToParcel(Parcel parcel, int i) {
    }

    public GraphicBuffer(int i, int i2, int i3, int i4) {
    }

    private GraphicBuffer(Parcel parcel) {
    }
}
