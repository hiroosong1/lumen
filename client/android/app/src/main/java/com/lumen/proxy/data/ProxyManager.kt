package com.lumen.proxy.data

import android.content.Context
import android.content.Intent
import com.lumen.proxy.service.LumenVpnService
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

// ProxyManager 管理 Go 内核生命周期和 VPN 服务
class ProxyManager {

    private val _isRunning = MutableStateFlow(false)
    val isRunning: StateFlow<Boolean> = _isRunning.asStateFlow()

    private val _stats = MutableStateFlow(ProxyStats())
    val stats: StateFlow<ProxyStats> = _stats.asStateFlow()

    private val _selectedProxy = MutableStateFlow("")
    val selectedProxy: StateFlow<String> = _selectedProxy.asStateFlow()

    private val _proxyNodes = MutableStateFlow<List<ProxyNode>>(emptyList())
    val proxyNodes: StateFlow<List<ProxyNode>> = _proxyNodes.asStateFlow()

    // gomobile bind 生成的 Bridge 实例
    // 实际使用时: private val bridge = Lumen.newBridge()
    // private val bridge: Any? = null

    fun start() {
        // val err = bridge.startFromYAML(yamlConfig)
        // if (err == null) {
        //     _isRunning.value = true
        // }
        _isRunning.value = true
    }

    fun stop() {
        // bridge.stop()
        _isRunning.value = false
    }

    fun selectProxy(group: String, proxy: String) {
        // bridge.selectProxy(group, proxy)
        _selectedProxy.value = proxy
    }

    fun refreshStats() {
        // val json = bridge.getStatsJSON()
        // 解析 JSON 更新 _stats
    }

    fun updateNodes(nodes: List<ProxyNode>) {
        _proxyNodes.value = nodes
    }
}

data class ProxyStats(
    val upload: Long = 0,
    val download: Long = 0,
    val connects: Long = 0
)

data class ProxyNode(
    val name: String,
    val type: String,
    val server: String,
    val port: Int,
    val latency: Int = -1
)
