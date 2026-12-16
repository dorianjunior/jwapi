package x.x.jwstudy

import android.content.Context
import android.util.Base64
import android.util.Log
import java.io.File
import java.io.IOException
import java.security.SecureRandom
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

/** Executa o servidor Go (libjwstudy.so) como processo filho do aplicativo. */
object Server {
    const val URL_BASE = "http://127.0.0.1:8080"
    private const val TAG = "JWStudy"
    private const val READY_LINE = "JW_READY"
    private const val TIMEOUT_MS = 20_000L

    /**
     * Outros aplicativos alcançam 127.0.0.1, então o servidor só atende quem enviar este código.
     * Ele existe apenas na memória e muda a cada execução do aplicativo.
     */
    private val token: String = ByteArray(32).let {
        SecureRandom().nextBytes(it)
        Base64.encodeToString(it, Base64.URL_SAFE or Base64.NO_PADDING or Base64.NO_WRAP)
    }
    val cookie = "jw_token=$token; Path=/; HttpOnly; SameSite=Strict"

    private var running: Instance? = null

    private class Instance(val process: Process) {
        /** Liberado quando o servidor avisa que está pronto ou quando ele termina. */
        val settled = CountDownLatch(1)
        @Volatile var ready = false
        val usable get() = ready && process.isAlive
    }

    /** Bloqueia até o servidor responder. Não chame na thread principal. */
    @Synchronized
    fun ensureRunning(context: Context): Boolean {
        val deadline = System.currentTimeMillis() + TIMEOUT_MS
        try {
            while (true) {
                // O aviso vem da saída do nosso processo: outro app na porta 8080 não consegue imitá-lo.
                val current = running?.takeIf { it.process.isAlive } ?: start(context).also { running = it }
                current.settled.await(deadline - System.currentTimeMillis(), TimeUnit.MILLISECONDS)
                if (current.usable) return true
                if (System.currentTimeMillis() >= deadline) return false
                // Um servidor da execução anterior pode ainda estar fechando a porta e o banco.
                Thread.sleep(500)
            }
        } catch (e: IOException) {
            Log.e(TAG, "Falha ao iniciar o servidor", e)
            return false
        }
    }

    private fun start(context: Context): Instance {
        // O Android só permite executar binários que vieram do APK, em nativeLibraryDir.
        val binary = File(context.applicationInfo.nativeLibraryDir, "libjwstudy.so")
        val builder = ProcessBuilder(binary.path)
            .directory(context.filesDir)
            .redirectErrorStream(true)
        builder.environment().apply {
            put("JW_DATA_DIR", File(context.filesDir, "jwstudy").path)
            put("JW_TOKEN", token)
            // O servidor se encerra quando a entrada dele fecha, ou seja, quando o app termina.
            put("JW_PARENT_PIPE", "1")
            put("HOME", context.filesDir.path)
            put("TMPDIR", context.cacheDir.path)
        }
        val instance = Instance(builder.start())
        thread(isDaemon = true, name = "jwstudy-log") {
            try {
                instance.process.inputStream.bufferedReader().forEachLine {
                    if (it == READY_LINE) {
                        instance.ready = true
                        instance.settled.countDown()
                    } else {
                        Log.i(TAG, it)
                    }
                }
            } catch (_: IOException) {
                // O processo terminou.
            }
            instance.process.waitFor()
            instance.settled.countDown()
        }
        return instance
    }
}
