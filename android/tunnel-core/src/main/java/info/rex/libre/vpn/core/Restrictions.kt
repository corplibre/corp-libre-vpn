package info.rex.libre.vpn.core

import android.content.Context
import android.content.RestrictionsManager
import android.os.Bundle
import android.os.Parcelable

/** Reads the application restrictions as plain maps and lists. */
internal fun readRestrictions(context: Context): Map<String, Any?> {
    val manager = context.getSystemService(Context.RESTRICTIONS_SERVICE) as? RestrictionsManager
    val values = manager?.applicationRestrictions?.toPlainMap().orEmpty()
    // Some agents can only put strings: the list of tunnels may arrive as JSON text.
    val text = values[ManagedConfig.TUNNELS] as? String ?: return values
    return values + (ManagedConfig.TUNNELS to (parseJsonList(text) ?: text))
}

@Suppress("DEPRECATION")
private fun Bundle.toPlainMap(): Map<String, Any?> = keySet().associateWith { plain(get(it)) }

private fun plain(value: Any?): Any? = when (value) {
    is Bundle -> value.toPlainMap()
    is Array<*> -> if (value.all { it is Parcelable }) value.map(::plain) else value.toList()
    else -> value
}

private fun parseJsonList(text: String): List<Map<String, Any?>>? = try {
    val array = org.json.JSONArray(text)
    (0 until array.length()).map { i ->
        val item = array.getJSONObject(i)
        item.keys().asSequence().associateWith { item.get(it) as Any? }
    }
} catch (_: org.json.JSONException) {
    null
}
