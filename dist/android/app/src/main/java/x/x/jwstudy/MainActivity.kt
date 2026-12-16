package x.x.jwstudy

import android.annotation.SuppressLint
import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.view.View
import android.webkit.CookieManager
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.TextView
import kotlin.concurrent.thread

class MainActivity : Activity() {
    private lateinit var webview: WebView
    private lateinit var status: TextView
    private var starting = false
    private var loaded = false

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)
        status = findViewById(R.id.status)
        webview = findViewById(R.id.webview)
        webview.settings.apply {
            javaScriptEnabled = true
            domStorageEnabled = true
            builtInZoomControls = true
            displayZoomControls = false
        }
        webview.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                if (isLocal(request.url)) return false
                openExternally(request.url)
                return true
            }
        }
        status.setOnClickListener { startServer() }
    }

    // O Android pode encerrar o servidor em segundo plano, por isso a checagem a cada retorno.
    override fun onStart() {
        super.onStart()
        startServer()
    }

    override fun onDestroy() {
        webview.destroy()
        super.onDestroy()
    }

    @Suppress("OVERRIDE_DEPRECATION", "DEPRECATION")
    override fun onBackPressed() {
        if (loaded && webview.canGoBack()) webview.goBack() else super.onBackPressed()
    }

    private fun startServer() {
        if (starting) return
        starting = true
        if (!loaded) status.setText(R.string.starting)
        thread(name = "jwstudy-start") {
            val ready = Server.ensureRunning(applicationContext)
            runOnUiThread {
                starting = false
                if (!isDestroyed) onServerChecked(ready)
            }
        }
    }

    private fun onServerChecked(ready: Boolean) {
        webview.visibility = if (ready) View.VISIBLE else View.INVISIBLE
        status.visibility = if (ready) View.GONE else View.VISIBLE
        if (!ready) {
            status.setText(R.string.start_failed)
        } else if (!loaded) {
            loaded = true
            // A página só pode ser pedida depois que o código de acesso estiver gravado.
            CookieManager.getInstance().setCookie(Server.URL_BASE, Server.cookie) {
                if (!isDestroyed) webview.loadUrl(Server.URL_BASE)
            }
        }
    }

    private fun isLocal(url: Uri) = url.toString().startsWith("${Server.URL_BASE}/")

    private fun openExternally(url: Uri) {
        if (url.scheme != "https" && url.scheme != "http") return
        try {
            startActivity(Intent(Intent.ACTION_VIEW, url))
        } catch (_: ActivityNotFoundException) {
            // Nenhum navegador instalado.
        }
    }
}
