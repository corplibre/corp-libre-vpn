package info.rex.libre.vpn.n3iwf

import info.rex.libre.vpn.core.Engine
import info.rex.libre.vpn.core.EngineException
import info.rex.libre.vpn.core.EngineHost
import info.rex.libre.vpn.core.IpPrefix
import info.rex.libre.vpn.core.NetworkParams
import info.rex.libre.vpn.core.Profile
import info.rex.libre.vpn.core.Stats
import org.json.JSONObject
import java.io.File

/**
 * A 5G UE over non-3GPP access: IKEv2 with EAP-5G into an N3IWF, one PDU session, and the VPN
 * interface gets the address of that session.
 *
 * The connection file is a JSON object: "n3ue" (n3iwue configuration), "ca", "cert", "key" (PEM),
 * "serverName", "routes" (what enters the tunnel) and "apps" (which applications).
 */
class N3iwfEngine : Engine {
    override val protocol = "n3iwf"

    override fun validate(profile: Profile): String? = try {
        val json = JSONObject(profile.config)
        val missing = listOf("n3ue", "ca", "cert", "key", "serverName").firstOrNull { json.optString(it).isEmpty() }
        when {
            missing != null -> "bad_config:missing_$missing"
            strings(json, "routes").mapNotNull(IpPrefix::parse).isEmpty() -> "bad_config:missing_routes"
            else -> null
        }
    } catch (_: Exception) {
        "bad_config"
    }

    override fun start(profile: Profile, host: EngineHost): Engine.Session {
        val json = JSONObject(profile.config)
        // The stack reads files. They live in the app's private cache only while registering.
        val dir = File(System.getProperty("java.io.tmpdir"), "n3iwf").apply { mkdirs() }
        val result = try {
            fun put(name: String, text: String) = File(dir, name).apply { writeText(text) }
            val config = put("n3ue.yaml", json.getString("n3ue"))
            put("ca.pem", json.getString("ca"))
            put("ue.pem", json.getString("cert"))
            put("ue.key", json.getString("key"))
            N3iwf.start(config.path, dir.path, json.getString("serverName"))
        } finally {
            dir.listFiles()?.forEach { it.delete() }
        }
        val words = result.split(" ")
        if (words[0] != "ok") throw EngineException(words.getOrElse(1) { "n3iwf_failed" })
        val session = words[2].toInt()
        var index = 0
        val sockets = generateSequence { N3iwf.socket(index++).takeIf { it >= 0 } }.toList()
        // Without this the IKE and ESP packets would loop into the VPN they carry.
        if (sockets.isEmpty() || !sockets.all(host::protect)) throw EngineException("n3iwf_protect_failed")
        val fd = host.establish(
            NetworkParams(
                addresses = listOf(IpPrefix(words[1], 32)),
                routes = strings(json, "routes").mapNotNull(IpPrefix::parse),
                mtu = 1280,
                includedApps = strings(json, "apps"),
            )
        )
        N3iwf.attach(fd)
        return object : Engine.Session {
            override fun stop() = N3iwf.stop(session)
            override fun stats() = Stats()
        }
    }

    private fun strings(json: JSONObject, key: String): List<String> {
        val array = json.optJSONArray(key) ?: return emptyList()
        return (0 until array.length()).map { array.getString(it) }
    }
}
