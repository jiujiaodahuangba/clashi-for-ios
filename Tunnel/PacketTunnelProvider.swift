import ClashiCore
import Foundation
import NetworkExtension

final class PacketTunnelProvider: NEPacketTunnelProvider {
    private let lifecycle = DispatchQueue(label: "com.clashi.packet-tunnel.lifecycle")
    private var startup: ((Error?) -> Void)?
    private var generation = UUID()
    private var running = false

    override func startTunnel(
        options: [String: NSObject]?,
        completionHandler: @escaping (Error?) -> Void
    ) {
        lifecycle.async {
            guard self.startup == nil, !self.running else {
                completionHandler(self.error("VPN 已在启动或运行。"))
                return
            }
            do {
                guard let provider = self.protocolConfiguration as? NETunnelProviderProtocol,
                      let idString = provider.providerConfiguration?[ProjectConfiguration.currentProfileKey] as? String,
                      let id = UUID(uuidString: idString)
                else { throw ConfigurationError.profileMissing }
                let profile = try TunnelProfile.load(id: id)
                let directory = try ProjectConfiguration.runtimeDirectory(for: profile.core)
                let token = UUID()
                self.generation = token
                self.startup = completionHandler
                self.setTunnelNetworkSettings(self.networkSettings()) { settingError in
                    self.lifecycle.async {
                        guard self.generation == token, let callback = self.startup else { return }
                        self.startup = nil
                        if let settingError {
                            callback(settingError)
                            return
                        }
                        let problem = CoreStart(profile.core.rawValue, profile.configuration, directory.path) ?? "无法调用 VPN 内核。"
                        if problem.isEmpty {
                            self.running = true
                            callback(nil)
                        } else {
                            self.setTunnelNetworkSettings(nil) { _ in callback(self.error(problem)) }
                        }
                    }
                }
            } catch {
                completionHandler(error)
            }
        }
    }

    override func stopTunnel(with reason: NEProviderStopReason, completionHandler: @escaping () -> Void) {
        lifecycle.async {
            self.generation = UUID()
            let callback = self.startup
            self.startup = nil
            callback?(self.error("VPN 启动已取消。"))
            if self.running {
                CoreStop()
                self.running = false
            }
            completionHandler()
        }
    }

    private func error(_ message: String) -> NSError {
        NSError(domain: "Clashi.PacketTunnel", code: 1, userInfo: [NSLocalizedDescriptionKey: message])
    }

    private func networkSettings() -> NEPacketTunnelNetworkSettings {
        let settings = NEPacketTunnelNetworkSettings(tunnelRemoteAddress: "127.0.0.1")
        settings.mtu = 1400

        let ipv4 = NEIPv4Settings(addresses: ["172.19.0.1"], subnetMasks: ["255.255.255.252"])
        ipv4.includedRoutes = [.default()]
        settings.ipv4Settings = ipv4

        let ipv6 = NEIPv6Settings(addresses: ["fdfe:dcba:9876::1"], networkPrefixLengths: [126])
        ipv6.includedRoutes = [.default()]
        settings.ipv6Settings = ipv6

        let dns = NEDNSSettings(servers: ["172.19.0.2"])
        dns.matchDomains = [""]
        settings.dnsSettings = dns
        return settings
    }
}
