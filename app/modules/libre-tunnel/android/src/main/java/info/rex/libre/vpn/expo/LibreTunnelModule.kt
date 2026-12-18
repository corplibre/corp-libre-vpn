package info.rex.libre.vpn.expo

import android.app.Activity
import android.content.Intent
import android.net.Uri
import android.net.VpnService
import android.provider.OpenableColumns
import com.google.android.gms.common.ConnectionResult
import com.google.android.gms.common.GoogleApiAvailability
import com.google.mlkit.vision.barcode.common.Barcode
import com.google.mlkit.vision.codescanner.GmsBarcodeScannerOptions
import com.google.mlkit.vision.codescanner.GmsBarcodeScanning
import expo.modules.kotlin.Promise
import expo.modules.kotlin.exception.CodedException
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import info.rex.libre.vpn.core.QrPayload
import info.rex.libre.vpn.core.Snapshot
import info.rex.libre.vpn.core.Trigger
import info.rex.libre.vpn.core.TunnelController

/**
 * State and actions. Delivered configuration and stored keys never cross into JavaScript; only what
 * the person types into the add form goes the other way, into native storage.
 */
class LibreTunnelModule : Module() {
  private val context get() = appContext.reactContext ?: throw CodedException("no_context")
  private val controller get() = TunnelController.get(context)
  private val listener: (Snapshot) -> Unit = { sendEvent(CHANGE, it.toMap()) }

  override fun definition() = ModuleDefinition {
    Name("LibreTunnel")
    Events(CHANGE)

    OnStartObserving { controller.addListener(listener) }
    OnStopObserving { controller.removeListener(listener) }

    /** Re-reads the managed configuration and applies it. */
    AsyncFunction("refresh") { promise: Promise ->
      controller.handle(Trigger.ConfigChanged) { promise.resolve(it.toMap()) }
    }

    /** Current state without applying anything, for polling statistics. */
    AsyncFunction("getStatus") { promise: Promise ->
      controller.snapshot { promise.resolve(it.toMap()) }
    }

    AsyncFunction("connect") { name: String, promise: Promise ->
      controller.handle(Trigger.UserConnect(name)) { promise.resolve(it.toMap()) }
    }

    AsyncFunction("disconnect") { promise: Promise ->
      controller.handle(Trigger.UserDisconnect) { promise.resolve(it.toMap()) }
    }

    /** Lets the person pick a configuration file. Its content is read and kept natively. */
    AsyncFunction("pickProfile") {
      val activity = appContext.currentActivity ?: throw CodedException("no_activity")
      val intent = Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*")
      activity.startActivityForResult(intent, REQUEST_FILE)
    }

    /** Reads a connection from a QR code. The scanner is Google Play's: no camera permission here. */
    AsyncFunction("scanProfile") { promise: Promise ->
      val activity = appContext.currentActivity ?: throw CodedException("no_activity")
      // Without Play services the scan never answers, and the button would seem dead.
      if (GoogleApiAvailability.getInstance().isGooglePlayServicesAvailable(activity) != ConnectionResult.SUCCESS) {
        controller.importFailed("qr_unavailable") { promise.resolve(it.toMap()) }
        return@AsyncFunction
      }
      val options = GmsBarcodeScannerOptions.Builder().setBarcodeFormats(Barcode.FORMAT_QR_CODE).build()
      GmsBarcodeScanning.getClient(activity, options).startScan()
        .addOnSuccessListener { code ->
          val connection = code.rawValue?.let(QrPayload::read)
          if (connection == null) {
            controller.importFailed("qr_not_a_connection") { promise.resolve(it.toMap()) }
          } else {
            controller.importProfile(connection.name, connection.content) { promise.resolve(it.toMap()) }
          }
        }
        .addOnCanceledListener { controller.snapshot { promise.resolve(it.toMap()) } }
        .addOnFailureListener { controller.importFailed("qr_unavailable") { promise.resolve(it.toMap()) } }
    }

    /** A connection typed in by the person. The same policy and validation as a file apply. */
    AsyncFunction("addProfile") { name: String, content: String, promise: Promise ->
      controller.importProfile(name, content) { promise.resolve(it.toMap()) }
    }

    /** Demo only: a connection that exists because the HSS accepted the subscriber. */
    AsyncFunction("addSubscriber") { server: String, subscriber: String, password: String, promise: Promise ->
      try {
        val content = Subscriber.register(server.trim(), subscriber.trim(), password.trim())
        val name = "network-${subscriber.trim()}"
        controller.removeProfile(name)
        controller.importProfile(name, content) { promise.resolve(it.toMap()) }
      } catch (e: Subscriber.Refused) {
        controller.importFailed(e.code)
        controller.snapshot { promise.resolve(it.toMap()) }
      } catch (e: Exception) {
        controller.importFailed("registration_unreachable")
        controller.snapshot { promise.resolve(it.toMap()) }
      }
    }

    AsyncFunction("renameProfile") { name: String, label: String, promise: Promise ->
      controller.renameProfile(name, label) { promise.resolve(it.toMap()) }
    }

    AsyncFunction("removeProfile") { name: String, promise: Promise ->
      controller.removeProfile(name) { promise.resolve(it.toMap()) }
    }

    OnActivityResult { _, result ->
      val uri = result.data?.data
      if (result.requestCode == REQUEST_FILE && result.resultCode == Activity.RESULT_OK && uri != null) {
        importFile(uri)
      }
    }

    /** Shows the system VPN consent dialog. Only offered when this app owns the VPN slot. */
    AsyncFunction("requestPermission") {
      val activity = appContext.currentActivity ?: throw CodedException("no_activity")
      VpnService.prepare(activity)?.let { activity.startActivityForResult(it, REQUEST_VPN) }
    }
  }

  private fun importFile(uri: Uri) {
    try {
      val resolver = context.contentResolver
      val fileName = resolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use {
        if (it.moveToFirst()) it.getString(0) else null
      } ?: uri.lastPathSegment.orEmpty()
      val bytes = resolver.openInputStream(uri)?.use { input ->
        val buffer = ByteArray(MAX_FILE_BYTES + 1)
        var length = 0
        while (length < buffer.size) {
          val read = input.read(buffer, length, buffer.size - length)
          if (read < 0) break
          length += read
        }
        buffer.copyOf(length)
      } ?: return controller.importFailed("file_unreadable")
      if (bytes.size > MAX_FILE_BYTES) return controller.importFailed("file_too_large")
      controller.importProfile(fileName.removeSuffix(".conf"), bytes.decodeToString())
    } catch (e: Exception) {
      controller.importFailed("file_unreadable")
    }
  }

  private fun Snapshot.toMap(): Map<String, Any?> = mapOf(
    "managed" to managed,
    "slotOwner" to slotOwner.value,
    "state" to state.name.lowercase(),
    "activeTunnel" to activeTunnel,
    "selectedTunnel" to selectedTunnel,
    "error" to error,
    "needsPermission" to needsPermission,
    "alwaysOn" to alwaysOn,
    "allowSwitch" to allowSwitch,
    "allowUserDisconnect" to allowUserDisconnect,
    "allowUserProfiles" to allowUserProfiles,
    "tunnels" to tunnels.map {
      mapOf(
        "name" to it.name, "label" to it.label, "protocol" to it.protocol, "addedByUser" to it.addedByUser,
        "server" to it.server,
      )
    },
    "problems" to problems.map { mapOf("tunnel" to it.tunnel, "code" to it.code) },
    // JavaScript numbers are doubles.
    "rxBytes" to stats.rxBytes.toDouble(),
    "txBytes" to stats.txBytes.toDouble(),
    "connectedSince" to connectedSince.toDouble(),
    "address" to address,
    "apps" to apps,
    "stage" to stage,
    "attemptStarted" to attemptStarted.toDouble(),
    "failedStage" to failedStage,
  )

  private companion object {
    const val CHANGE = "onChange"
    const val REQUEST_VPN = 4711
    const val REQUEST_FILE = 4712
    const val MAX_FILE_BYTES = 64 * 1024
  }
}
