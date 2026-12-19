package info.rex.libre.vpn.core

import android.annotation.SuppressLint
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageManager
import android.net.VpnService
import android.os.Build
import android.util.Log
import java.util.ServiceLoader
import java.util.concurrent.CopyOnWriteArraySet
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

enum class TunnelState { DISCONNECTED, CONNECTING, CONNECTED, FAILED }

data class TunnelInfo(
    val name: String,
    val label: String,
    val protocol: String,
    val addedByUser: Boolean,
    val server: String? = null,
)

/** Everything a UI may know. Contains no configuration content. */
data class Snapshot(
    val managed: Boolean,
    val slotOwner: SlotOwner,
    val state: TunnelState,
    val activeTunnel: String?,
    val selectedTunnel: String?,
    val error: String?,
    val needsPermission: Boolean,
    val alwaysOn: Boolean,
    val allowSwitch: Boolean,
    val allowUserDisconnect: Boolean,
    val allowUserProfiles: Boolean,
    val tunnels: List<TunnelInfo>,
    val problems: List<Problem>,
    val stats: Stats,
    /** When the running tunnel came up, or 0. */
    val connectedSince: Long = 0,
    /** The addresses of the running tunnel. */
    val address: String? = null,
    /** The only apps whose traffic the running tunnel carries, by their names; empty for all. */
    val apps: List<String> = emptyList(),
    /** How far the attempt under way has come, or 0 if the protocol does not tell. */
    val stage: Int = 0,
    /** When the attempt under way began, or 0. */
    val attemptStarted: Long = 0,
    /** The stage at which the last attempt failed, or 0. */
    val failedStage: Int = 0,
)

/**
 * Owns the single tunnel of the app. All changes run on one thread.
 * Re-reads the managed configuration on every change and at every entry point.
 */
class TunnelController private constructor(private val context: Context) {
    private val worker = Executors.newSingleThreadExecutor { Thread(it, "libre-vpn-controller") }
    private val engines: Map<String, Engine> by lazy {
        ServiceLoader.load(Engine::class.java, Engine::class.java.classLoader).associateBy { it.protocol }
    }
    private val store = ProfileStore(context)
    private val listeners = CopyOnWriteArraySet<(Snapshot) -> Unit>()

    private var stored = store.load()
    private var config = ManagedConfig.parse(emptyMap(), ::validate)
    private var running: Profile? = null
    private var session: Engine.Session? = null
    private var state = TunnelState.DISCONNECTED
    private var error: String? = null
    /** The last import failure. It is about the file the person picked, so a refresh must not drop it. */
    private var importFailure: String? = null
    private var needsPermission = false
    private var current: Host? = null
    private var connectedSince = 0L
    @Volatile private var stage = 0
    private var attemptStarted = 0L
    private var failedStage = 0
    @Volatile private var published: Snapshot? = null
    // The engine that is busy starting, which occupies the worker until it returns.
    @Volatile private var starting: Engine? = null
    // Changes whenever a tunnel is started or stopped, which cancels a pending reconnection.
    private var epoch = 0
    // Attempts made to bring a lost tunnel back; negative when none is being brought back.
    private var attempts = -1
    // Whether those attempts are for a tunnel that was up, or one that never got an answer.
    private var dropped = false
    private val timer = android.os.Handler(android.os.Looper.getMainLooper())

    init {
        val receiver = object : BroadcastReceiver() {
            override fun onReceive(context: Context, intent: Intent) {
                handle(Trigger.ConfigChanged)
            }
        }
        // Delivered only to receivers registered at run time, not to the manifest.
        val filter = IntentFilter(Intent.ACTION_APPLICATION_RESTRICTIONS_CHANGED)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            context.registerReceiver(receiver, filter, Context.RECEIVER_NOT_EXPORTED)
        } else {
            context.registerReceiver(receiver, filter)
        }
    }

    fun addListener(listener: (Snapshot) -> Unit) {
        listeners.add(listener)
    }

    fun removeListener(listener: (Snapshot) -> Unit) {
        listeners.remove(listener)
    }

    /** Re-reads the configuration and does what [trigger] and policy call for. */
    fun handle(trigger: Trigger, done: (Snapshot) -> Unit = {}) {
        // A stop must not wait behind the very attempt it is meant to end.
        if (trigger == Trigger.UserDisconnect && config.allowUserDisconnect) starting?.cancel()
        worker.execute {
            try {
                apply(trigger)
            } catch (e: Exception) {
                Log.e(TAG, "Failed to handle ${trigger.javaClass.simpleName}", e)
                fail("internal_error")
            }
            done(publish())
        }
    }

    fun snapshot(done: (Snapshot) -> Unit) {
        worker.execute { done(buildSnapshot()) }
    }

    /** Adds a profile the person picked, if policy allows it. */
    fun importProfile(name: String, content: String, done: (Snapshot) -> Unit = {}) {
        worker.execute {
            try {
                apply(Trigger.ConfigChanged)
                // An N3IWF connection file is a JSON object; a WireGuard file never starts with a brace.
                val protocol = if (content.trimStart().startsWith("{")) "n3iwf" else "wireguard"
                val profile = Profile(name.trim(), protocol, content)
                val problem = importProblem(profile, profiles(), config, ::validate)
                if (problem != null) {
                    Log.w(TAG, "Import rejected: $problem")
                    error = problem
                    importFailure = problem
                } else {
                    save(stored.copy(userProfiles = stored.userProfiles.filter { it.name != profile.name } + profile))
                    error = null
                }
            } catch (e: Exception) {
                Log.e(TAG, "Could not import a profile: ${e.javaClass.simpleName}")
                error = "internal_error"
                importFailure = error
            }
            done(publish())
        }
    }

    /** Deletes a profile the person added. Delivered profiles cannot be removed this way. */
    fun removeProfile(name: String, done: (Snapshot) -> Unit = {}) {
        worker.execute {
            // Stop first, so that deleting the running profile does not switch to another one.
            val runningIsOwn = running?.name == name && stored.profiles.none { it.name == name }
            if (runningIsOwn) stop(keepService = alwaysOn())
            save(
                stored.copy(
                    userProfiles = stored.userProfiles.filter { it.name != name },
                    userChoice = stored.userChoice.takeIf { it != name },
                )
            )
            error = null
            done(publish())
        }
    }

    /** Sets the name shown for a profile. An empty name goes back to the profile's own. */
    fun renameProfile(name: String, label: String, done: (Snapshot) -> Unit = {}) {
        worker.execute {
            val wanted = label.trim().take(MAX_LABEL)
            save(stored.copy(labels = if (wanted.isEmpty()) stored.labels - name else stored.labels + (name to wanted)))
            done(publish())
        }
    }

    /** Shows a failure that happened before the profile reached the controller. */
    fun importFailed(code: String, done: (Snapshot) -> Unit = {}) {
        worker.execute {
            error = code
            importFailure = code
            done(publish())
        }
    }

    /** The system or another app took the VPN away. Do not fight for it. */
    internal fun onRevoked() {
        worker.execute {
            stopSession()
            fail("revoked")
            LibreVpnService.stop()
            publish()
        }
    }

    internal fun onServiceDestroyed() {
        worker.execute {
            if (session != null) {
                stopSession()
                state = TunnelState.DISCONNECTED
                publish()
            }
        }
    }

    private fun apply(trigger: Trigger) {
        config = ManagedConfig.parse(readRestrictions(context), ::validate)
        config.problems.forEach { Log.w(TAG, "Managed configuration: ${it.code} (${it.tunnel ?: "-"})") }
        var next = stored.copy(profiles = mergeProfiles(stored.profiles, config))
        when (trigger) {
            is Trigger.UserConnect -> next = next.copy(userDisconnected = false)
            Trigger.Boot, Trigger.AlwaysOn -> next = next.copy(userDisconnected = false)
            else -> {}
        }
        save(next)

        val situation = Situation(
            config, profiles(), running, stored.userChoice, stored.userDisconnected, alwaysOn(),
        )
        val action = decide(situation, trigger)
        Log.i(
            TAG,
            "${trigger.javaClass.simpleName}: ${action.javaClass.simpleName} " +
                "(tunnels=${situation.profiles.size}, managed=${config.managed}, alwaysOn=${situation.alwaysOn})",
        )
        when (action) {
            is Action.Start -> {
                if (trigger is Trigger.UserConnect) save(stored.copy(userChoice = trigger.name))
                start(action.profile)
            }
            is Action.Stop -> {
                if (action.reason == "user") save(stored.copy(userDisconnected = true))
                stop(keepService = action.reason != "user" && alwaysOn())
            }
            is Action.Reject -> {
                Log.w(TAG, "Rejected: ${action.reason}")
                error = action.reason
            }
            Action.Keep -> {
                // Drop errors about a configuration that is no longer there, but not a failed import.
                if (session == null && profiles().isEmpty() && (error == null || error != importFailure)) {
                    state = TunnelState.DISCONNECTED
                    error = null
                }
                needsPermission = needsPermission && permissionMissing()
            }
        }
    }

    private fun profiles() = effectiveProfiles(stored.profiles, stored.userProfiles, config)

    private fun alwaysOn() = LibreVpnService.alwaysOn(tunnelUp = session != null)

    private fun permissionMissing(): Boolean =
        config.slotOwner == SlotOwner.VPN_APP && VpnService.prepare(context) != null

    private fun lost(host: Host) {
        val profile = running
        if (host !== current || session == null || profile == null) return
        Log.w(TAG, "Connection lost: ${profile.name}")
        stopSession()
        attempts = 0
        dropped = true
        keepTrying()
        publish()
    }

    /** Shows that the lost tunnel is being brought back, and schedules the next attempt. */
    private fun keepTrying() {
        state = TunnelState.CONNECTING
        error = "connection_lost"
        retryLater()
    }

    private fun retryLater() {
        val expected = epoch
        val delay = minOf(RECONNECT_FIRST_MILLIS shl minOf(attempts, 4), RECONNECT_MAX_MILLIS)
        timer.postDelayed({
            worker.execute {
                if (epoch == expected && attempts >= 0) {
                    attempts++
                    Log.i(TAG, "Reconnecting, attempt $attempts")
                    // Through the policy, so that a disconnect or a new configuration is honoured.
                    apply(Trigger.Retry)
                    publish()
                }
            }
        }, delay)
    }

    private fun start(profile: Profile) {
        epoch++
        // Only reached when this app owns the slot: prepare() alone can take it from another app.
        needsPermission = VpnService.prepare(context) != null
        if (needsPermission) {
            Log.w(TAG, "Waiting for the user to allow the VPN")
            state = TunnelState.DISCONNECTED
            error = null
            return
        }
        val engine = engines[profile.protocol] ?: return fail("unsupported_protocol")
        state = TunnelState.CONNECTING
        error = null
        stage = 0
        attemptStarted = System.currentTimeMillis()
        publish()
        var host: Host? = null
        try {
            val service = LibreVpnService.obtain(context)
            // The new interface replaces the old one, so the old engine is stopped afterwards
            // and traffic does not leave the VPN in between.
            val onLost: (Host) -> Unit = { lostHost -> worker.execute { lost(lostHost) } }
            starting = engine
            val next = try {
                engine.start(profile, Host(service, profile, onLost, ::progressed).also { host = it })
            } finally {
                starting = null
            }
            session?.stop()
            current = host
            attempts = -1
            dropped = false
            session = next
            running = profile
            state = TunnelState.CONNECTED
            failedStage = 0
            connectedSince = System.currentTimeMillis()
            Log.i(TAG, "Connected: ${profile.name}")
        } catch (e: Exception) {
            val code = (e as? EngineException)?.code ?: "start_failed"
            Log.e(TAG, "Could not connect ${profile.name}: $code", e)
            failedStage = stage
            stage = 0
            attemptStarted = 0
            // Keep the previous tunnel, unless the new interface has already replaced it.
            if (host?.established == true) stopSession()
            if (session != null) {
                state = TunnelState.CONNECTED
                error = code
            } else if (dropped) {
                keepTrying()
            } else {
                fail(code)
                // Nobody answered: the device may simply not be on a network that reaches it yet.
                if (code in WORTH_RETRYING) {
                    attempts = maxOf(attempts, 0)
                    retryLater()
                }
            }
        }
    }

    private fun stop(keepService: Boolean) {
        failedStage = 0
        attempts = -1
        dropped = false
        stopSession()
        state = TunnelState.DISCONNECTED
        error = null
        if (!keepService) LibreVpnService.stop()
    }

    private fun stopSession() {
        epoch++
        session?.stop()
        session = null
        running = null
    }

    private fun fail(code: String) {
        state = TunnelState.FAILED
        error = code
    }

    private fun save(next: StoredState) {
        if (next != stored) {
            stored = next
            store.save(next)
        }
    }

    private fun validate(profile: Profile): String? {
        val engine = engines[profile.protocol] ?: return "unsupported_protocol"
        return engine.validate(profile)
    }

    private fun appName(id: String): String = try {
        context.packageManager.run { getApplicationLabel(getApplicationInfo(id, 0)).toString() }
    } catch (_: PackageManager.NameNotFoundException) {
        id
    }

    private fun buildSnapshot() = Snapshot(
        managed = config.managed,
        slotOwner = config.slotOwner,
        state = state,
        activeTunnel = running?.name,
        selectedTunnel = selectProfile(config, profiles(), stored.userChoice)?.name,
        error = error,
        needsPermission = needsPermission,
        alwaysOn = alwaysOn(),
        allowSwitch = config.allowSwitch,
        allowUserDisconnect = config.allowUserDisconnect,
        allowUserProfiles = config.allowUserProfiles,
        tunnels = profiles().map { own ->
            val label = stored.labels[own.name]
                ?: engines[own.protocol]?.label(own)
                ?: own.name.removeSuffix(".json").removeSuffix(".conf")
            val added = stored.profiles.none { it.name == own.name }
            TunnelInfo(own.name, label, own.protocol, added, engines[own.protocol]?.server(own))
        },
        problems = config.problems,
        stats = session?.stats() ?: Stats(),
        connectedSince = if (session == null) 0 else connectedSince,
        address = if (session == null) null else current?.address,
        apps = if (session == null) emptyList() else current?.apps.orEmpty().map(::appName),
        stage = if (state == TunnelState.CONNECTING) stage else 0,
        attemptStarted = if (state == TunnelState.CONNECTING) attemptStarted else 0,
        failedStage = failedStage,
    )

    private fun publish(): Snapshot {
        val snapshot = buildSnapshot()
        published = snapshot
        listeners.forEach { it(snapshot) }
        return snapshot
    }

    /** Called from the engine's side thread while the worker is busy starting it. */
    private fun progressed(next: Int) {
        stage = next
        val snapshot = published?.copy(stage = next) ?: return
        listeners.forEach { it(snapshot) }
    }

    private class Host(
        private val service: LibreVpnService,
        private val profile: Profile,
        private val onLost: (Host) -> Unit,
        private val onProgress: (Int) -> Unit,
    ) : EngineHost {
        override fun progress(stage: Int) = onProgress(stage)

        var established = false
            private set
        var address: String? = null
            private set
        var apps: List<String> = emptyList()
            private set

        override fun establish(params: NetworkParams): Int {
            val effective = params.restrictedBy(profile)
            val builder = service.newBuilder()
            builder.setSession(profile.name)
            effective.addresses.forEach { builder.addAddress(it.address, it.length) }
            effective.routes.forEach { builder.addRoute(it.address, it.length) }
            effective.dnsServers.forEach { builder.addDnsServer(it) }
            effective.searchDomains.forEach { builder.addSearchDomain(it) }
            if (effective.includedApps.isNotEmpty()) {
                val added = effective.includedApps.count { addIfInstalled { builder.addAllowedApplication(it) } }
                // With no allowed app left, Android would send every app into the tunnel.
                if (added == 0) throw EngineException("allowed_apps_not_installed")
            } else {
                effective.excludedApps.forEach { addIfInstalled { builder.addDisallowedApplication(it) } }
            }
            if (!effective.fullTunnel) {
                builder.allowFamily(android.system.OsConstants.AF_INET)
                builder.allowFamily(android.system.OsConstants.AF_INET6)
            }
            builder.setMtu(effective.mtu)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) builder.setMetered(false)
            service.setUnderlyingNetworks(null)
            builder.setBlocking(true)
            val descriptor = builder.establish() ?: throw EngineException("tun_creation_failed")
            established = true
            address = effective.addresses.joinToString(", ") { it.address }
            apps = effective.includedApps.toList()
            return descriptor.detachFd()
        }

        override fun protect(socketFd: Int): Boolean = service.protect(socketFd)

        override fun lost() = onLost(this)

        private fun addIfInstalled(add: () -> Unit): Boolean = try {
            add()
            true
        } catch (_: PackageManager.NameNotFoundException) {
            false
        }
    }

    companion object {
        private const val TAG = "LibreVpn/Controller"
        // Nobody answered, or the other end did not finish: a later attempt may well succeed.
        private val WORTH_RETRYING = setOf("n3iwf_no_answer", "n3iwf_no_session")
        private const val RECONNECT_FIRST_MILLIS = 3_000L
        private const val RECONNECT_MAX_MILLIS = 60_000L
        private const val MAX_LABEL = 40

        // Holds the application context only.
        @SuppressLint("StaticFieldLeak")
        private var instance: TunnelController? = null

        @Synchronized
        fun get(context: Context): TunnelController =
            instance ?: TunnelController(context.applicationContext).also { instance = it }

        /** How long to wait for the system to create the service. */
        internal val SERVICE_TIMEOUT = TimeUnit.SECONDS.toMillis(5)
    }
}
