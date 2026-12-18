package info.rex.libre.vpn.n3iwf;

/** The UE stack (IKEv2, EAP-5G, NAS, PDU session, userspace ESP and GRE). */
final class N3iwf {
    static {
        System.loadLibrary("libren3iwf");
    }

    private N3iwf() {
    }

    /** Registers and opens the PDU session. Returns "ok address session" or "error code". */
    static native String start(String configPath, String certDir, String serverName, int attempt);

    /** Makes the {@link #start} of this attempt give up. May be called from any thread. */
    static native void cancel(int attempt);

    /** How far the running {@link #start} has come: 1 connecting, 2 authenticating, 3 opening the session. */
    static native int stage();

    static native int socket(int index);

    static native void attach(int tunFd);

    /** Ends the given session; does nothing if a newer one has replaced it. */
    static native void stop(int session);

    /** Blocks until the session ends. Returns 1 if the connection was lost, 0 if it was stopped. */
    static native int await(int session);

    /** Bytes of the applications' packets received (0) or sent (1) by the running session. */
    static native long traffic(int sent);
}
