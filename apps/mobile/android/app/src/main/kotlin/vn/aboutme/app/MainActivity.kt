package vn.aboutme.app

import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.provider.DocumentsContract
import android.view.WindowManager
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.io.File
import java.util.concurrent.Executors

class MainActivity : FlutterActivity() {
    private val disk = Executors.newSingleThreadExecutor()
    private var saving: Pair<File, MethodChannel.Result>? = null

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
                "saveFile" -> saveFile(File(call.argument<String>("path")!!), result)
                else -> result.notImplemented()
            }
        }
    }

    private fun saveFile(file: File, result: MethodChannel.Result) {
        if (saving != null) {
            result.error("busy", null, null)
            return
        }
        val request =
            Intent(Intent.ACTION_CREATE_DOCUMENT)
                .addCategory(Intent.CATEGORY_OPENABLE)
                .setType("application/pdf")
                .putExtra(Intent.EXTRA_TITLE, file.name)
        saving = file to result
        try {
            startActivityForResult(request, SAVE_FILE)
        } catch (missing: ActivityNotFoundException) {
            saving = null
            result.error("unavailable", missing.message, null)
        }
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        if (requestCode != SAVE_FILE) {
            super.onActivityResult(requestCode, resultCode, data)
            return
        }
        val (file, result) = saving ?: return
        saving = null
        val target = data?.data
        if (resultCode != Activity.RESULT_OK || target == null) {
            result.success(false)
            return
        }
        copyTo(target, file, result)
    }

    private fun copyTo(target: Uri, file: File, result: MethodChannel.Result) {
        val main = Handler(Looper.getMainLooper())
        disk.execute {
            val isCopied =
                runCatching {
                    contentResolver.openOutputStream(target, "wt")!!.use { output ->
                        file.inputStream().use { it.copyTo(output) }
                    }
                }.isSuccess
            if (!isCopied) runCatching { DocumentsContract.deleteDocument(contentResolver, target) }
            main.post { if (isCopied) result.success(true) else result.error("failed", null, null) }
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
        const val SAVE_FILE = 7301
        val sessionFiles = listOf(
            "session",
            "FlutterSecureKeyStorage:session",
            "FlutterSecureStorageConfiguration:session",
        )
    }
}
