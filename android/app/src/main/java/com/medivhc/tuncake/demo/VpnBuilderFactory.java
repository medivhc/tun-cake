package com.medivhc.tuncake.demo;

import android.net.VpnService;

/**
 * Kotlin maps VpnService.Builder as a Java inner class and rejects the
 * constructor in some Kotlin/AGP combinations. Keep the one-line construction in
 * Java so the demo stays readable across toolchains.
 */
public final class VpnBuilderFactory {
    private VpnBuilderFactory() {
    }

    public static VpnService.Builder create(VpnService service) {
        return service.new Builder();
    }
}
