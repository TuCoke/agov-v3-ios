package com.autogo.server.vdisplay;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class PreviewGeometry {
    public final float height;
    public final float left;
    public final boolean rotated;
    public final float scale;
    public final int sourceHeight;
    public final int sourceWidth;
    public final float top;
    public final float width;

    public PreviewGeometry(int i, int i2, int i3, int i4, boolean z) {
        if (i <= 0 || i2 <= 0 || i3 <= 0 || i4 <= 0) {
            throw new IllegalArgumentException("Positive dimensions required");
        }
        this.sourceWidth = i;
        this.sourceHeight = i2;
        this.rotated = z;
        int i5 = z ? i2 : i;
        i = z ? i : i2;
        float f = i3;
        float f2 = i5;
        float f3 = i4;
        float f4 = i;
        float fMin = Math.min(f / f2, f3 / f4);
        this.scale = fMin;
        float f5 = f2 * fMin;
        this.width = f5;
        float f6 = f4 * fMin;
        this.height = f6;
        this.left = (f - f5) / 2.0f;
        this.top = (f3 - f6) / 2.0f;
    }

    public boolean contains(float f, float f2) {
        float f3 = this.left;
        if (f >= f3) {
            float f4 = this.top;
            if (f2 >= f4 && f < f3 + this.width && f2 < f4 + this.height) {
                return true;
            }
        }
        return false;
    }

    public int[] source(float f, float f2) {
        float f3 = f - this.left;
        float f4 = this.scale;
        float f5 = f3 / f4;
        float f6 = (f2 - this.top) / f4;
        boolean z = this.rotated;
        float f7 = z ? f6 : f5;
        if (z) {
            f6 = this.sourceHeight - f5;
        }
        return new int[]{Math.max(0, Math.min(this.sourceWidth - 1, (int) f7)), Math.max(0, Math.min(this.sourceHeight - 1, (int) f6))};
    }

    public float[] corners() {
        if (!this.rotated) {
            float f = this.left;
            float f2 = this.top;
            return new float[]{f, f2, this.width + f, f2, f, f2 + this.height};
        }
        float f3 = this.left;
        float f4 = this.width;
        float f5 = this.top;
        return new float[]{f3 + f4, f5, f4 + f3, this.height + f5, f3, f5};
    }
}
