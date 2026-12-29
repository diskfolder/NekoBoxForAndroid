package io.nekohasekai.sagernet.fmt.wireguard

import moe.matsuri.nb4a.SingBoxOptions
import moe.matsuri.nb4a.utils.Util
import moe.matsuri.nb4a.utils.listByLineOrComma

fun parseReserved(anyStr: String): List<Int>? {
    val list = anyStr.listByLineOrComma()
    if (list.size == 3) {
        val values = list.map { s ->
            s.replace("[", "")
                .replace("]", "")
                .replace(" ", "")
                .toIntOrNull() ?: return decodeReserved(anyStr)
        }
        require(values.all { it in 0..255 }) { "reserved value out of range: $anyStr" }
        return values
    }
    return decodeReserved(anyStr)
}

private fun decodeReserved(anyStr: String): List<Int>? {
    val bytes = try {
        Util.b64Decode(anyStr.trim())
    } catch (_: Exception) {
        throw IllegalArgumentException("invalid reserved value: $anyStr")
    }
    require(bytes.size == 3) { "invalid reserved value, required 3 bytes: $anyStr" }
    return bytes.map { it.toInt() and 0xff }
}

fun buildSingBoxEndpointWireguardBean(bean: WireGuardBean): SingBoxOptions.Endpoint_WireGuardOptions {
    return SingBoxOptions.Endpoint_WireGuardOptions().apply {
        type = "wireguard"
        address = bean.localAddress.listByLineOrComma()
        private_key = bean.privateKey
        mtu = bean.mtu
        peers = mutableListOf(SingBoxOptions.WireGuardPeer().apply {
            address = bean.serverAddress
            port = bean.serverPort
            public_key = bean.peerPublicKey
            if (bean.peerPreSharedKey.isNotBlank()) pre_shared_key = bean.peerPreSharedKey
            allowed_ips = listOf("0.0.0.0/0", "::/0")
            if (bean.reserved.isNotBlank()) parseReserved(bean.reserved)?.let { reserved = it }
        })
    }
}
