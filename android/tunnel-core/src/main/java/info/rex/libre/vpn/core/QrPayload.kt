package info.rex.libre.vpn.core

import java.util.Base64
import java.util.zip.GZIPInputStream

/**
 * A connection shown as a QR code: the text of a connection file (WireGuard, or the N3IWF JSON
 * object), or for files too large for one code, [PACKED] followed by the base64 of its gzip.
 */
object QrPayload {
    const val PACKED = "LVPN1:"
    private const val MAX_BYTES = 64 * 1024

    class Connection(val name: String, val content: String)

    /** Null if the code is not a connection. Whether the connection is usable is checked on import. */
    fun read(text: String): Connection? {
        val content = if (text.startsWith(PACKED)) unpack(text.substring(PACKED.length)) ?: return null else text
        val trimmed = content.trim()
        val wireGuard = trimmed.lineSequence().any { it.trim().equals("[Interface]", ignoreCase = true) }
        if (!wireGuard && !trimmed.startsWith("{")) return null
        // Named after the server, so that a second code for another server does not replace the first.
        val server = Regex("""(?im)(?:^\s*Endpoint\s*=|IPSecIfaceAddr:)\s*([0-9A-Za-z.\-]+)""").find(
            trimmed.replace("\\n", "\n"),
        )?.groupValues?.get(1)
        return Connection(listOfNotNull("qr", server).joinToString("-"), trimmed)
    }

    private fun unpack(data: String): String? = try {
        GZIPInputStream(Base64.getDecoder().decode(data.trim()).inputStream()).use { input ->
            val buffer = ByteArray(MAX_BYTES + 1)
            var length = 0
            while (length < buffer.size) {
                val read = input.read(buffer, length, buffer.size - length)
                if (read < 0) break
                length += read
            }
            if (length > MAX_BYTES) null else buffer.decodeToString(0, length)
        }
    } catch (_: Exception) {
        null
    }
}
