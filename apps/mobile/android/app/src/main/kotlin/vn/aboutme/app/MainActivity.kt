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
    private val main = Handler(Looper.getMainLooper())
    private val outgoing get() = File(cacheDir, OUTGOING)
    private var saving: MethodChannel.Result? = null
    private var isSaving = false
    private var isPicking = false

    override fun onCreate(savedInstanceState: Bundle?) {
        isPicking = savedInstanceState?.getBoolean(PICKING) ?: false
        isSaving = isPicking
        if (!isPicking) outgoing.delete()
        super.onCreate(savedInstanceState)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            setRecentsScreenshotEnabled(false)
        }
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        outState.putBoolean(PICKING, isPicking)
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
        if (isSaving) {
            result.error("busy", null, null)
            return
        }
        isSaving = true
        saving = result
        disk.execute {
            val isReady = runCatching { file.copyTo(outgoing, overwrite = true) }.isSuccess
            main.post { if (isReady && !isDestroyed) pickPlace(file.name) else finishSaving(null) }
        }
    }

    private fun pickPlace(name: String) {
        val request =
            Intent(Intent.ACTION_CREATE_DOCUMENT)
                .addCategory(Intent.CATEGORY_OPENABLE)
                .setType("application/pdf")
                .putExtra(Intent.EXTRA_TITLE, name)
        try {
            startActivityForResult(request, SAVE_FILE)
            isPicking = true
        } catch (missing: ActivityNotFoundException) {
            finishSaving(null)
        }
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        if (requestCode != SAVE_FILE) {
            super.onActivityResult(requestCode, resultCode, data)
            return
        }
        isPicking = false
        val target = data?.data
        if (resultCode != Activity.RESULT_OK || target == null) {
            finishSaving(false)
            return
        }
        disk.execute {
            val isCopied = runCatching { copyTo(target) }.isSuccess
            if (!isCopied) runCatching { DocumentsContract.deleteDocument(contentResolver, target) }
            main.post { finishSaving(if (isCopied) true else null) }
        }
    }

    private fun copyTo(target: Uri) {
        val output =
            runCatching { contentResolver.openOutputStream(target, "wt") }.getOrNull()
                ?: contentResolver.openOutputStream(target, "w")!!
        output.use { outgoing.inputStream().use { source -> source.copyTo(it) } }
    }

    private fun finishSaving(isSaved: Boolean?) {
        val result = saving
        saving = null
        isSaving = false
        outgoing.delete()
        if (isSaved == null) result?.error("failed", null, null) else result?.success(isSaved)
    }

    override fun onDestroy() {
        disk.shutdown()
        super.onDestroy()
    }

    private fun commitSession(result: MethodChannel.Result) {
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
        const val PICKING = "picking"
        const val OUTGOING = "outgoing.pdf"
        val sessionFiles = listOf(
            "session",
            "FlutterSecureKeyStorage:session",
            "FlutterSecureStorageConfiguration:session",
        )
    }
}
