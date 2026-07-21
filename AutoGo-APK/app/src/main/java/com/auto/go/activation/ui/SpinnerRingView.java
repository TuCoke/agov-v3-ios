package com.auto.go.activation.ui;

import android.animation.ValueAnimator;
import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.RadialGradient;
import android.graphics.RectF;
import android.graphics.Shader;
import android.graphics.SweepGradient;
import android.util.AttributeSet;
import android.view.View;
import android.view.animation.LinearInterpolator;

public class SpinnerRingView extends View {

    private final Paint outerPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Paint innerPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Paint corePaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final RectF outerRect = new RectF();
    private final RectF innerRect = new RectF();

    private float outerAngle = 0f;
    private float innerAngle = 0f;
    private float breathScale = 1f;
    private ValueAnimator outerAnimator;
    private ValueAnimator innerAnimator;
    private ValueAnimator breathAnimator;

    public SpinnerRingView(Context context) {
        super(context);
        init();
    }

    public SpinnerRingView(Context context, AttributeSet attrs) {
        super(context, attrs);
        init();
    }

    private void init() {
        outerPaint.setStyle(Paint.Style.STROKE);
        outerPaint.setStrokeCap(Paint.Cap.ROUND);

        innerPaint.setStyle(Paint.Style.STROKE);
        innerPaint.setStrokeCap(Paint.Cap.ROUND);

        outerAnimator = ValueAnimator.ofFloat(0f, 360f);
        outerAnimator.setDuration(2400);
        outerAnimator.setRepeatCount(ValueAnimator.INFINITE);
        outerAnimator.setInterpolator(new LinearInterpolator());
        outerAnimator.addUpdateListener(a -> {
            outerAngle = (float) a.getAnimatedValue();
            invalidate();
        });

        innerAnimator = ValueAnimator.ofFloat(360f, 0f);
        innerAnimator.setDuration(1600);
        innerAnimator.setRepeatCount(ValueAnimator.INFINITE);
        innerAnimator.setInterpolator(new LinearInterpolator());
        innerAnimator.addUpdateListener(a -> innerAngle = (float) a.getAnimatedValue());

        breathAnimator = ValueAnimator.ofFloat(0.4f, 1f, 0.4f);
        breathAnimator.setDuration(2000);
        breathAnimator.setRepeatCount(ValueAnimator.INFINITE);
        breathAnimator.addUpdateListener(a -> breathScale = (float) a.getAnimatedValue());

        outerAnimator.start();
        innerAnimator.start();
        breathAnimator.start();
    }

    @Override
    protected void onDraw(Canvas canvas) {
        super.onDraw(canvas);
        float w = getWidth();
        float h = getHeight();
        float cx = w / 2f;
        float cy = h / 2f;

        float outerStroke = w * 0.04f;
        float innerStroke = w * 0.03f;
        float outerPad = outerStroke + 4;
        float innerPad = w * 0.15f;

        outerRect.set(outerPad, outerPad, w - outerPad, h - outerPad);
        innerRect.set(innerPad, innerPad, w - innerPad, h - innerPad);

        int[] colors = {0xFF58A6FF, 0xFF818CF8, 0xFF3B82F6, 0x0058A6FF};
        float[] positions = {0f, 0.3f, 0.7f, 1f};
        SweepGradient outerGradient = new SweepGradient(cx, cy, colors, positions);
        outerPaint.setShader(outerGradient);
        outerPaint.setStrokeWidth(outerStroke);

        canvas.save();
        canvas.rotate(outerAngle, cx, cy);
        canvas.drawArc(outerRect, 0, 270, false, outerPaint);
        canvas.restore();

        int[] innerColors = {0xFF818CF8, 0xFFA78BFA, 0xFF58A6FF, 0x00818CF8};
        SweepGradient innerGradient = new SweepGradient(cx, cy, innerColors, positions);
        innerPaint.setShader(innerGradient);
        innerPaint.setStrokeWidth(innerStroke);

        canvas.save();
        canvas.rotate(innerAngle, cx, cy);
        canvas.drawArc(innerRect, 0, 200, false, innerPaint);
        canvas.restore();

        float coreRadius = w * 0.12f * breathScale;
        RadialGradient coreGradient = new RadialGradient(cx, cy, Math.max(coreRadius, 1f),
                0xFF58A6FF, 0x0058A6FF, Shader.TileMode.CLAMP);
        corePaint.setShader(coreGradient);
        canvas.drawCircle(cx, cy, coreRadius, corePaint);
    }

    @Override
    protected void onDetachedFromWindow() {
        super.onDetachedFromWindow();
        if (outerAnimator != null) outerAnimator.cancel();
        if (innerAnimator != null) innerAnimator.cancel();
        if (breathAnimator != null) breathAnimator.cancel();
    }
}
