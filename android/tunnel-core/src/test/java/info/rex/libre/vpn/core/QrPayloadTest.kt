package info.rex.libre.vpn.core

import java.io.ByteArrayOutputStream
import java.util.Base64
import java.util.zip.GZIPOutputStream
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class QrPayloadTest {
    private fun packed(text: String): String {
        val bytes = ByteArrayOutputStream()
        GZIPOutputStream(bytes).use { it.write(text.toByteArray()) }
        return QrPayload.PACKED + Base64.getEncoder().encodeToString(bytes.toByteArray())
    }

    @Test
    fun wireGuardText() {
        val text = "[Interface]\nPrivateKey = x\n[Peer]\nEndpoint = vpn.example.org:51820\n"
        val connection = QrPayload.read(text)!!
        assertEquals("qr-vpn.example.org", connection.name)
        assertEquals(text.trim(), connection.content)
    }

    @Test
    fun packedConnectionFile() {
        val json = """{"n3ue":"N3IWFInformation:\n  IPSecIfaceAddr: 192.0.2.7\n","serverName":"n3"}"""
        val connection = QrPayload.read(packed(json))!!
        assertEquals("qr-192.0.2.7", connection.name)
        assertEquals(json, connection.content)
    }

    @Test
    fun otherCodesAreRefused() {
        assertNull(QrPayload.read("https://example.org/"))
        assertNull(QrPayload.read(QrPayload.PACKED + "not base64 !"))
        assertNull(QrPayload.read(packed("{" + "a".repeat(70_000))))
    }
}
