package info.rex.libre.vpn.n3iwf;

/** The UE stack (IKEv2, EAP-5G, NAS, PDU session, userspace ESP and GRE). */
final class N3iwf {
    static {
        System.loadLibrary("libren3iwf");
    }

    private N3iwf() {
    }

    /** Registers and opens the PDU session. Returns "ok address session" or "error code". */
    static native String start(String configPath, String certDir, String serverName);

    static native int socket(int index);

    static native void attach(int tunFd);

    /** Ends the given session; does nothing if a newer one has replaced it. */
    static native void stop(int session);
}
