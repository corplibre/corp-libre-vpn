package info.rex.libre.vpn.expo

import java.net.HttpURLConnection
import java.net.URL
import java.security.KeyPairGenerator
import java.util.Base64
import javax.crypto.Mac
import javax.crypto.spec.SecretKeySpec
import org.json.JSONObject

/**
 * Demo only. Registers a freshly made key with the gateway, which checks the subscriber against the
 * HSS. The password proves the subscriber and is not kept; the private key never leaves the device.
 */
internal object Subscriber {
  class Refused(val code: String) : Exception(code)

  /** Returns the wg-quick text for the registered key. */
  fun register(server: String, subscriber: String, password: String): String {
    // XDH keys end with the 32 raw bytes in both their PKCS#8 and X.509 forms.
    val pair = KeyPairGenerator.getInstance("XDH").generateKeyPair()
    val encoder = Base64.getEncoder()
    val privateKey = encoder.encodeToString(pair.private.encoded.takeLast(32).toByteArray())
    val publicKey = encoder.encodeToString(pair.public.encoded.takeLast(32).toByteArray())

    val nonce = post(server, "/nonce", JSONObject().put("subscriber", subscriber)).getString("nonce")
    val mac = Mac.getInstance("HmacSHA256").apply { init(SecretKeySpec(password.toByteArray(), "HmacSHA256")) }
    val response = mac.doFinal("$nonce\n$publicKey".toByteArray()).joinToString("") { "%02x".format(it) }
    val out = post(
      server,
      "/register",
      JSONObject().put("subscriber", subscriber).put("nonce", nonce).put("public_key", publicKey)
        .put("response", response),
    )
    // Only the Libre Corp phone app goes through the tunnel; everything else stays outside.
    return "[Interface]\nPrivateKey = $privateKey\nAddress = ${out.getString("address")}\n" +
      "IncludedApplications = info.rex.libre.phone\n\n" +
      "[Peer]\nPublicKey = ${out.getString("server_public_key")}\nEndpoint = ${out.getString("endpoint")}\n" +
      "AllowedIPs = ${out.getString("allowed_ips")}\nPersistentKeepalive = ${out.getInt("keepalive")}\n"
  }

  private fun post(server: String, path: String, body: JSONObject): JSONObject {
    val connection = URL("http://$server$path").openConnection() as HttpURLConnection
    try {
      connection.connectTimeout = 5000
      connection.readTimeout = 8000
      connection.instanceFollowRedirects = false
      connection.doOutput = true
      connection.setRequestProperty("Content-Type", "application/json")
      connection.outputStream.use { it.write(body.toString().toByteArray()) }
      val status = connection.responseCode
      val stream = if (status == 200) connection.inputStream else connection.errorStream
      val json = JSONObject(stream?.bufferedReader()?.use { it.readText() } ?: "{}")
      if (status != 200) throw Refused(json.optString("error", "http_$status"))
      return json
    } finally {
      connection.disconnect()
    }
  }
}
