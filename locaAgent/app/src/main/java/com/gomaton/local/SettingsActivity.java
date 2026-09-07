package com.gomaton.local;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;
import android.os.Bundle;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.widget.Button;
import android.widget.CheckBox;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.SeekBar;
import android.widget.TextView;

import com.gomaton.local.asr.Asr;
import com.gomaton.local.overlay.OverlayService;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;

/**
 * 模型设置。脱机版没有后台,模型只能在这里配。
 *
 * 【这一页的成败在于少打字】。手机上手输 https:// 和一串模型名是最劝退的一步,
 * 所以做成"选服务商 → 只粘 Key"。自定义那档留给自建/中转的用户。
 */
public class SettingsActivity extends Activity {

    private EditText etBase, etModel, etKey;
    private TextView tvTest, tvSteps, tvAbout, btnEye;
    private SeekBar sbSteps;
    private CheckBox cbOverlay;
    private boolean keyVisible = false;

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        setContentView(R.layout.activity_settings);

        etBase    = findViewById(R.id.etBase);
        etModel   = findViewById(R.id.etModel);
        etKey     = findViewById(R.id.etKey);
        tvTest    = findViewById(R.id.tvTest);
        tvSteps   = findViewById(R.id.tvSteps);
        tvAbout   = findViewById(R.id.tvAbout);
        btnEye    = findViewById(R.id.btnEye);
        sbSteps   = findViewById(R.id.sbSteps);
        cbOverlay = findViewById(R.id.cbOverlay);

        etBase.setText(Cfg.base(this));
        etModel.setText(Cfg.model(this));
        etKey.setText(Cfg.key(this));

        findViewById(R.id.btnBack).setOnClickListener(v -> finish());

        btnEye.setOnClickListener(v -> {
            keyVisible = !keyVisible;
            etKey.setInputType(keyVisible
                    ? InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD
                    : InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
            etKey.setSelection(etKey.getText().length());
            btnEye.setText(keyVisible ? "隐藏" : "显示");
        });

        buildVendors();

        sbSteps.setProgress(Cfg.maxSteps(this) - 5);
        tvSteps.setText("单次任务最多 " + Cfg.maxSteps(this) + " 步");
        sbSteps.setOnSeekBarChangeListener(new SeekBar.OnSeekBarChangeListener() {
            @Override public void onProgressChanged(SeekBar s, int p, boolean u) {
                tvSteps.setText("单次任务最多 " + (p + 5) + " 步");
            }
            @Override public void onStartTrackingTouch(SeekBar s) {}
            @Override public void onStopTrackingTouch(SeekBar s) {
                Cfg.setMaxSteps(SettingsActivity.this, s.getProgress() + 5);
            }
        });

        cbOverlay.setChecked(Cfg.autoOverlay(this));
        cbOverlay.setOnCheckedChangeListener((v, c) -> Cfg.setAutoOverlay(this, c));

        // 两个滑块都【边拖边生效】。做成"拖完才应用"的话,用户得来回退出去看效果 ——
        // 字号/透明度这两个值本来就只能靠眼睛调,看不见就等于调不了。
        //
        // 【原来还有一根"窗口大小"】方案改成底部单行条之后它没意义了(一行条没什么大小可调),
        // 一并删掉 —— 留着一根拖了没反应的滑块比没有更糟。
        slider(R.id.sbFont, R.id.tvFont, "字体大小", 80, Cfg.overlayFont(this),
                v -> Cfg.setOverlayFont(this, v));
        // 透明度下限 35%:再低字就浮在底下的界面上,谁也读不清。
        slider(R.id.sbAlpha, R.id.tvAlpha, "不透明度", 35, Cfg.overlayAlpha(this),
                v -> Cfg.setOverlayAlpha(this, v));

        findViewById(R.id.btnPreview).setOnClickListener(v -> openOverlay());

        CheckBox cbInApp = findViewById(R.id.cbInApp);
        cbInApp.setChecked(Cfg.overlayInApp(this));
        cbInApp.setOnCheckedChangeListener((v, c) -> Cfg.setOverlayInApp(this, c));

        ((Button) findViewById(R.id.btnTest)).setOnClickListener(v -> test());

        // 语音自检:识别内置的一段中文测试音频,只显示结果、不派任务。
        // 【分清故障在哪一层】用户报"说话没反应"时,这一下就能判断是麦克风/权限的问题
        // 还是识别引擎的问题;模拟器上没有真麦克风,这也是唯一能验通"音频→文字"的路。
        TextView tvAsr = findViewById(R.id.tvAsr);
        Button btnAsrTest = findViewById(R.id.btnAsrTest);
        btnAsrTest.setOnClickListener(v -> {
            btnAsrTest.setEnabled(false);
            tvAsr.setText("正在识别内置测试音频…");
            Asr.get().prepare(this, ok -> {
                if (!ok) {
                    runOnUiThread(() -> {
                        tvAsr.setText("语音模型没装上 —— 这个包可能不含离线语音");
                        btnAsrTest.setEnabled(true);
                    });
                    return;
                }
                try {
                    InputStream in = getAssets().open("test-cn.wav");
                    Asr.get().fromWav(in, new Asr.Callback() {
                        @Override public void partial(String t) {}
                        @Override public void result(String t) {
                            runOnUiThread(() -> {
                                tvAsr.setText(t.isEmpty()
                                        ? "识别引擎跑通了,但没出字 —— 音频可能是静音"
                                        : "识别引擎正常,听到:「" + t + "」");
                                btnAsrTest.setEnabled(true);
                            });
                        }
                        @Override public void error(String msg) {
                            runOnUiThread(() -> { tvAsr.setText("识别失败:" + msg); btnAsrTest.setEnabled(true); });
                        }
                    });
                } catch (Exception e) {
                    runOnUiThread(() -> { tvAsr.setText("读不到测试音频:" + e); btnAsrTest.setEnabled(true); });
                }
            });
        });


        tvAbout.setText("Gomaton 本地版 " + BuildInfo.VERSION
                + "\n手机直连模型厂商,任务和截图不经过任何中转服务器。"
                + "\nKey 只存在本机私有目录,卸载即消失。");
    }

    @Override
    protected void onResume() {
        super.onResume();
        // 进设置就把面板顶上来当预览 —— 调大小/字号/透明度时看不见效果等于没法调。
        // (从主界面过来时它本来就会展开,这里补上"直接回到设置页"那条路。)
        if (OverlayService.RUNNING) {
            Intent i = new Intent(this, OverlayService.class);
            i.putExtra(OverlayService.ACT, OverlayService.ACT_SHOW);
            startService(i);
        }
        TextView hint = findViewById(R.id.tvPreviewHint);
        hint.setVisibility(OverlayService.RUNNING ? View.GONE : View.VISIBLE);
    }

    @Override
    protected void onPause() {

        super.onPause();
        // 【离开就存】。做成"保存"按钮的话,一定会有人填完直接返回,回来发现全没了。
        Cfg.saveModel(this, etBase.getText().toString(),
                etKey.getText().toString(), etModel.getText().toString());
    }

    /**
     * 一根滑块的通用接线:标题实时跟着变、值立刻存、悬浮窗立刻重画。
     *
     * base 是最小值(SeekBar 只能从 0 开始,所以进度 = 真值 - base)。
     */
    private interface Save { void set(int v); }

    private void slider(int barId, int labelId, String name, int base, int cur, Save save) {
        TextView label = findViewById(labelId);
        SeekBar bar = findViewById(barId);
        label.setText(name + " " + cur + "%");
        bar.setProgress(Math.max(0, Math.min(bar.getMax(), cur - base)));
        bar.setOnSeekBarChangeListener(new SeekBar.OnSeekBarChangeListener() {
            @Override public void onProgressChanged(SeekBar s, int p, boolean u) {
                int v = p + base;
                label.setText(name + " " + v + "%");
                save.set(v);
                restyleOverlay();
            }
            @Override public void onStartTrackingTouch(SeekBar s) {}
            @Override public void onStopTrackingTouch(SeekBar s) {}
        });
    }

    /** 打开悬浮窗并展开 —— 没开的时候拖滑块什么都看不到,这个按钮就是给那种情况的。 */
    private void openOverlay() {
        if (!canOverlay()) {
            if (Build.VERSION.SDK_INT >= 23) {
                startActivity(new Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION,
                        Uri.parse("package:" + getPackageName())));
            }
            return;
        }
        Cfg.setOverlayOn(this, true);
        Intent i = new Intent(this, OverlayService.class);
        i.putExtra(OverlayService.ACT, OverlayService.ACT_SHOW);
        startService(i);
        // 服务起来要一小会儿(RUNNING 由它自己置上),延一下再收提示,
        // 否则那句"悬浮窗没开的时候拖滑块看不到变化"会一直挂着,而它明明已经开了。
        View hint = findViewById(R.id.tvPreviewHint);
        hint.postDelayed(() -> hint.setVisibility(OverlayService.RUNNING ? View.GONE : View.VISIBLE), 400);
    }

    private boolean canOverlay() {
        return Build.VERSION.SDK_INT < 23 || Settings.canDrawOverlays(this);
    }

    /** 把新的样式推给悬浮窗(它常驻在另一个 Service 里,改配置不会自己知道)。 */
    private void restyleOverlay() {
        if (!OverlayService.RUNNING) return;
        Intent i = new Intent(this, OverlayService.class);
        i.putExtra(OverlayService.ACT, OverlayService.ACT_RESTYLE);
        startService(i);
    }

    private void buildVendors() {
        LinearLayout box = findViewById(R.id.vendorBox);
        float d = getResources().getDisplayMetrics().density;
        for (String[] vendor : Cfg.VENDORS) {
            TextView t = new TextView(this);
            t.setText(vendor[0]);
            t.setTextSize(13);
            t.setTextColor(getResources().getColor(R.color.textMain));
            t.setBackgroundResource(R.drawable.chip_bg);
            t.setGravity(Gravity.CENTER);
            t.setPadding((int) (14 * d), (int) (9 * d), (int) (14 * d), (int) (9 * d));
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                    LinearLayout.LayoutParams.WRAP_CONTENT, LinearLayout.LayoutParams.WRAP_CONTENT);
            lp.rightMargin = (int) (8 * d);
            t.setLayoutParams(lp);
            t.setOnClickListener(v -> {
                // 只填地址和模型名,【不动 Key】—— 换服务商时 Key 也要换,但用户可能
                // 只是想换个模型名试试,把他刚粘好的 Key 清掉是最气人的。
                etBase.setText(vendor[1]);
                etModel.setText(vendor[2]);
                tvTest.setText("已填好 " + vendor[0] + " 的地址和模型名,粘上 Key 就能测");
                tvTest.setTextColor(getResources().getColor(R.color.muted));
            });
            box.addView(t);
        }
    }

    /**
     * 测试连接:真发一次最小请求。
     *
     * 【不做"本地校验一下格式"那种假测试】—— 用户点这个按钮就是想知道"能不能用",
     * 格式对但 Key 过期、模型名写错(厂商会回 400 而不是 404)、地址少个 /v1,
     * 这些只有真发一次才看得出来。云版在这上面栽过:模型名错被当成网络问题。
     */
    private void test() {
        String base = etBase.getText().toString().trim();
        String key = etKey.getText().toString().trim();
        String model = etModel.getText().toString().trim();
        if (base.isEmpty() || key.isEmpty() || model.isEmpty()) {
            tvTest.setText("三项都要填:接口地址、模型名、Key");
            tvTest.setTextColor(getResources().getColor(R.color.warn));
            return;
        }
        Cfg.saveModel(this, base, key, model);
        tvTest.setText("正在连 " + model + " …");
        tvTest.setTextColor(getResources().getColor(R.color.muted));

        new Thread(() -> {
            String r = ping(base, key, model);
            runOnUiThread(() -> {
                boolean ok = r == null;
                tvTest.setText(ok ? ("通了:" + model + " 可用") : r);
                tvTest.setTextColor(getResources().getColor(ok ? R.color.ok : R.color.danger));
            });
        }).start();
    }

    /** 发一条最小的 chat 请求。返回 null=通,否则是给人看的原因。 */
    private static String ping(String base, String key, String model) {
        HttpURLConnection c = null;
        try {
            String url = base.endsWith("/") ? base + "chat/completions" : base + "/chat/completions";
            c = (HttpURLConnection) new URL(url).openConnection();
            c.setRequestMethod("POST");
            c.setConnectTimeout(8000);
            c.setReadTimeout(20000);
            c.setDoOutput(true);
            c.setRequestProperty("Content-Type", "application/json");
            c.setRequestProperty("Authorization", "Bearer " + key);

            JSONArray msgs = new JSONArray();
            JSONObject m = new JSONObject();
            m.put("role", "user");
            m.put("content", "hi");
            msgs.put(m);
            JSONObject body = new JSONObject();
            body.put("model", model);
            body.put("messages", msgs);
            body.put("max_tokens", 8);

            try (OutputStream os = c.getOutputStream()) {
                os.write(body.toString().getBytes(StandardCharsets.UTF_8));
            }
            int code = c.getResponseCode();
            if (code == 200) return null;
            String detail = read(code >= 400 ? c.getErrorStream() : c.getInputStream());
            if (code == 401 || code == 403) return "Key 被拒(" + code + "):检查是不是复制少了字符,或者这张 Key 没开这个模型";
            if (code == 404) return "地址不对(404):接口地址通常要填到 /v1 那一层";
            if (code == 400) return "请求被拒(400):模型名多半写错了 —— " + brief(detail);
            return "失败(" + code + "):" + brief(detail);
        } catch (Exception e) {
            return "连不上:" + e.getMessage();
        } finally {
            if (c != null) c.disconnect();
        }
    }

    private static String read(InputStream in) {
        if (in == null) return "";
        StringBuilder sb = new StringBuilder();
        try (BufferedReader br = new BufferedReader(new InputStreamReader(in, StandardCharsets.UTF_8))) {
            String l;
            while ((l = br.readLine()) != null) sb.append(l);
        } catch (Exception ignored) {
        }
        return sb.toString();
    }

    private static String brief(String s) {
        if (s == null) return "";
        s = s.replaceAll("\\s+", " ").trim();
        return s.length() > 160 ? s.substring(0, 160) + "…" : s;
    }
}
