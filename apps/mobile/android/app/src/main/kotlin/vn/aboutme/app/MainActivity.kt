package vn.aboutme.app

import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.WindowManager
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.util.concurrent.Executors

class MainActivity : FlutterActivity() {
    private val disk = Executors.newSingleThreadExecutor()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            setRecentsScreenshotEnabled(false)
        }
    }

    override fun onPause() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) {
            window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
        super.onPause()
    }

    override fun onResume() {
        super.onResume()
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) {
            window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            "vn.aboutme.app/platform",
        ).setMethodCallHandler { call, result ->
            when (call.method) {
                "systemVersion" -> result.success(Build.VERSION.RELEASE)
                "commitSession" -> commitSession(result)
                else -> result.notImplemented()
            }
        }
    }

    override fun onDestroy() {
        disk.shutdown()
        super.onDestroy()
    }

    private fun commitSession(result: MethodChannel.Result) {
        val main = Handler(Looper.getMainLooper())
        disk.execute {
            val isWritten = runCatching {
                sessionFiles.map { getSharedPreferences(it, MODE_PRIVATE).edit().commit() }.all { it }
            }.getOrDefault(false)
            main.post { result.success(isWritten) }
        }
    }

    // flutter_secure_storage 11.2.0 names these files after storageNamespace and writes them with apply()
    private companion object {
        val sessionFiles = listOf(
            "session",
            "FlutterSecureKeyStorage:session",
            "FlutterSecureStorageConfiguration:session",
        )
    }
}
