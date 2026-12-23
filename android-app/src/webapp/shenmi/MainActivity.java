package webapp.shenmi;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.Intent;
import android.content.res.Configuration;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.provider.MediaStore;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;

public class MainActivity extends Activity {
    private static final String PANEL_URL = "http://127.0.0.1:23333";
    private static final int FILE_CHOOSER_REQ = 1001;

    private WebView webView;
    private ValueCallback<Uri[]> pendingCallback;
    private int insetTopDp = 0;
    private int insetBottomDp = 0;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        FrameLayout root = new FrameLayout(this);
        root.setLayoutParams(new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT
        ));

        // Edge-to-edge: let wallpaper bleed behind transparent status/nav bars while passing safe insets to WebView
        root.setOnApplyWindowInsetsListener((view, insets) -> {
            float density = getResources().getDisplayMetrics().density;
            if (density <= 0f) density = 1f;
            int topPx, bottomPx, imeBottomPx = 0;
            if (Build.VERSION.SDK_INT >= 30) {
                android.graphics.Insets sys = insets.getInsets(WindowInsets.Type.systemBars());
                android.graphics.Insets ime = insets.getInsets(WindowInsets.Type.ime());
                topPx = sys.top;
                bottomPx = sys.bottom;
                imeBottomPx = ime.bottom;
            } else {
                topPx = insets.getSystemWindowInsetTop();
                bottomPx = insets.getSystemWindowInsetBottom();
            }
            insetTopDp = Math.round(topPx / density);
            insetBottomDp = Math.round(bottomPx / density);
            // Only apply bottom view padding when soft keyboard (IME) is open
            view.setPadding(0, 0, 0, imeBottomPx > bottomPx ? imeBottomPx : 0);
            injectSafeInsets();
            return insets;
        });

        webView = new WebView(this);
        webView.setLayoutParams(new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT
        ));
        root.addView(webView);
        setContentView(root);
        applySystemBarAppearance();

        configureWebView(webView);

        if (savedInstanceState != null) {
            webView.restoreState(savedInstanceState);
        } else {
            // Clear stale HTTP asset cache on cold launch (keeps localStorage/IndexedDB/login intact)
            webView.clearCache(true);
            webView.loadUrl(PANEL_URL);
        }
    }

    private void injectSafeInsets() {
        if (webView == null) return;
        String js = "document.documentElement.style.setProperty('--sfm-inset-top','" + insetTopDp + "px');"
                + "document.documentElement.style.setProperty('--sfm-inset-bottom','" + insetBottomDp + "px');";
        webView.evaluateJavascript(js, null);
    }

    private void applySystemBarAppearance() {
        Window window = getWindow();
        if (window == null) return;
        View decor = window.getDecorView();
        if (decor == null) return;

        boolean night = (getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK)
                == Configuration.UI_MODE_NIGHT_YES;
        window.setStatusBarColor(Color.TRANSPARENT);
        window.setNavigationBarColor(Color.TRANSPARENT);

        if (Build.VERSION.SDK_INT >= 30) {
            window.setDecorFitsSystemWindows(false);
            final int mask = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                    | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
            final int appearance = night ? 0 : mask;
            WindowInsetsController ctrl = decor.getWindowInsetsController();
            if (ctrl != null) {
                ctrl.setSystemBarsAppearance(appearance, mask);
            } else {
                decor.post(() -> {
                    WindowInsetsController posted = decor.getWindowInsetsController();
                    if (posted != null) {
                        posted.setSystemBarsAppearance(appearance, mask);
                    }
                });
            }
        } else if (Build.VERSION.SDK_INT >= 23) {
            int flags = decor.getSystemUiVisibility()
                    | View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                    | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
                    | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION;
            if (night) {
                flags &= ~View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR;
            } else {
                flags |= View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR;
            }
            decor.setSystemUiVisibility(flags);
        }
    }

    private void configureWebView(WebView wv) {
        WebSettings s = wv.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setDatabaseEnabled(true);
        s.setAllowContentAccess(true);
        s.setAllowFileAccess(false);
        s.setSupportMultipleWindows(false);
        s.setUseWideViewPort(true);
        s.setLoadWithOverviewMode(true);
        s.setCacheMode(WebSettings.LOAD_DEFAULT);

        wv.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                Uri uri = request.getUrl();
                if (uri == null) return false;
                String host = uri.getHost();
                if ("127.0.0.1".equals(host) || "localhost".equals(host)) {
                    return false;
                }
                try {
                    startActivity(new Intent(Intent.ACTION_VIEW, uri));
                } catch (ActivityNotFoundException ignored) {
                }
                return true;
            }

            @Override
            public void onPageFinished(WebView view, String url) {
                super.onPageFinished(view, url);
                injectSafeInsets();
            }

            @Override
            public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
                if (request != null && request.isForMainFrame()) {
                    showOfflineFallback(view);
                }
            }
        });

        wv.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(
                    WebView webView,
                    ValueCallback<Uri[]> filePathCallback,
                    FileChooserParams fileChooserParams
            ) {
                clearPendingCallback();
                pendingCallback = filePathCallback;

                boolean wantsImages = isImageChooser(fileChooserParams);
                Intent intent = buildChooserIntent(fileChooserParams, wantsImages);
                try {
                    startActivityForResult(intent, FILE_CHOOSER_REQ);
                    return true;
                } catch (ActivityNotFoundException e) {
                    // Fallback to generic ACTION_GET_CONTENT if Photo Picker is unavailable
                    try {
                        Intent fallback = new Intent(Intent.ACTION_GET_CONTENT);
                        fallback.addCategory(Intent.CATEGORY_OPENABLE);
                        fallback.setType(wantsImages ? "image/*" : "*/*");
                        startActivityForResult(Intent.createChooser(fallback, "选择文件"), FILE_CHOOSER_REQ);
                        return true;
                    } catch (ActivityNotFoundException ignored) {
                        clearPendingCallback();
                        return false;
                    }
                }
            }
        });
    }

    private boolean isImageChooser(WebChromeClient.FileChooserParams params) {
        if (params == null) return false;
        String[] types = params.getAcceptTypes();
        if (types == null || types.length == 0) return false;
        boolean hasAny = false;
        for (String t : types) {
            if (t == null || t.trim().isEmpty()) continue;
            hasAny = true;
            if (!t.trim().toLowerCase().startsWith("image/")) {
                return false;
            }
        }
        return hasAny;
    }

    private Intent buildChooserIntent(WebChromeClient.FileChooserParams params, boolean wantsImages) {
        // Android 13+ native Photo Picker needs zero storage permissions and works reliably on Android 13-16
        if (wantsImages && Build.VERSION.SDK_INT >= 33) {
            Intent pick = new Intent(MediaStore.ACTION_PICK_IMAGES);
            pick.setType("image/*");
            return pick;
        }
        Intent get = new Intent(Intent.ACTION_GET_CONTENT);
        get.addCategory(Intent.CATEGORY_OPENABLE);
        get.setType(wantsImages ? "image/*" : "*/*");
        if (params != null && params.getMode() == WebChromeClient.FileChooserParams.MODE_OPEN_MULTIPLE) {
            get.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true);
        }
        return Intent.createChooser(get, wantsImages ? "选择背景图片" : "选择文件");
    }

    private void showOfflineFallback(WebView view) {
        String html = "<!DOCTYPE html><html lang='zh-hans'><head><meta charset='utf-8'>"
                + "<meta name='viewport' content='width=device-width,initial-scale=1'>"
                + "<style>:root{color-scheme:light dark}body{margin:0;min-height:100vh;display:grid;place-items:center;"
                + "font:15px/1.6 system-ui,sans-serif;background:#f6f9fc;color:#162e43}"
                + "@media(prefers-color-scheme:dark){body{background:#0e1823;color:#eff6ff}.card{background:#16232f;border-color:#334958}}"
                + ".card{max-width:340px;padding:24px;border-radius:20px;background:#fff;border:1px solid #dbe6eb;text-align:center}"
                + "h1{margin:0 0 8px;font-size:19px}p{margin:0 0 18px;opacity:.8;font-size:13px}"
                + "button{border:0;border-radius:12px;padding:11px 22px;background:#076b7c;color:#fff;font:600 15px system-ui;cursor:pointer}"
                + "</style></head><body><div class='card'><h1>神秘面板未响应</h1>"
                + "<p>请确认 SFM 模块已启用且后端正在运行（127.0.0.1:23333）。</p>"
                + "<button onclick=\"location.replace('" + PANEL_URL + "')\">重试连接</button>"
                + "</div></body></html>";
        view.loadDataWithBaseURL(PANEL_URL, html, "text/html", "UTF-8", null);
    }

    private void clearPendingCallback() {
        if (pendingCallback != null) {
            pendingCallback.onReceiveValue(null);
            pendingCallback = null;
        }
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        if (requestCode == FILE_CHOOSER_REQ) {
            ValueCallback<Uri[]> cb = pendingCallback;
            pendingCallback = null;
            if (cb == null) return;
            if (resultCode != RESULT_OK || data == null) {
                cb.onReceiveValue(null);
                return;
            }
            Uri single = data.getData();
            if (single != null) {
                cb.onReceiveValue(new Uri[]{single});
                return;
            }
            ClipData clip = data.getClipData();
            if (clip != null && clip.getItemCount() > 0) {
                Uri[] uris = new Uri[clip.getItemCount()];
                for (int i = 0; i < clip.getItemCount(); i++) {
                    uris[i] = clip.getItemAt(i).getUri();
                }
                cb.onReceiveValue(uris);
                return;
            }
            cb.onReceiveValue(null);
            return;
        }
        super.onActivityResult(requestCode, resultCode, data);
    }

    @Override
    public void onConfigurationChanged(Configuration newConfig) {
        super.onConfigurationChanged(newConfig);
        applySystemBarAppearance();
    }

    @Override
    public void onBackPressed() {
        if (webView != null && webView.canGoBack()) {
            webView.goBack();
        } else {
            super.onBackPressed();
        }
    }

    @Override
    protected void onSaveInstanceState(Bundle outState) {
        super.onSaveInstanceState(outState);
        if (webView != null) {
            webView.saveState(outState);
        }
    }

    @Override
    protected void onDestroy() {
        clearPendingCallback();
        if (webView != null) {
            webView.destroy();
            webView = null;
        }
        super.onDestroy();
    }
}
