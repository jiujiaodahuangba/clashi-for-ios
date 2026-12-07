import Foundation
import NetworkExtension
import SwiftUI

@MainActor
final class TunnelModel: ObservableObject {
    @Published private(set) var profiles: [TunnelProfile] = []
    @Published var selection: UUID?
    @Published private(set) var status: NEVPNStatus = .invalid
    @Published private(set) var busy = false
    @Published var error: String?

    private var manager: NETunnelProviderManager?

    var canChangeProfile: Bool { !busy && (status == .invalid || status == .disconnected) }

    func load() async {
        do {
            let directory = try ProjectConfiguration.appGroupContainer().appendingPathComponent("Profiles")
            try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
            profiles = try FileManager.default.contentsOfDirectory(at: directory, includingPropertiesForKeys: nil)
                .filter { $0.pathExtension == "json" }
                .compactMap { UUID(uuidString: $0.deletingPathExtension().lastPathComponent) }
                .compactMap { try? TunnelProfile.load(id: $0) }
                .sorted { $0.name.localizedStandardCompare($1.name) == .orderedAscending }
            let identifier = try ProjectConfiguration.providerIdentifier()
            let managers = try await NETunnelProviderManager.loadAllFromPreferences()
            manager = managers.first {
                ($0.protocolConfiguration as? NETunnelProviderProtocol)?.providerBundleIdentifier == identifier
            }
            let saved = (manager?.protocolConfiguration as? NETunnelProviderProtocol)?
                .providerConfiguration?[ProjectConfiguration.currentProfileKey] as? String
            if let id = saved.flatMap(UUID.init(uuidString:)), profiles.contains(where: { $0.id == id }) {
                selection = id
            } else {
                selection = profiles.first?.id
            }
        } catch {
            self.error = error.localizedDescription
        }
        updateStatus()
    }

    func updateStatus() {
        status = manager?.connection.status ?? .invalid
    }

    func showDisconnectError() async {
        guard status == .disconnected, let connection = manager?.connection else { return }
        do {
            try await connection.fetchLastDisconnectError()
        } catch {
            self.error = error.localizedDescription
        }
    }

    func save(_ profile: TunnelProfile) throws {
        try profile.save()
        profiles.append(profile)
        profiles.sort { $0.name.localizedStandardCompare($1.name) == .orderedAscending }
        if canChangeProfile { selection = profile.id }
    }

    func delete(_ offsets: IndexSet) {
        guard canChangeProfile else { return }
        let ids = offsets.map { profiles[$0].id }
        for id in ids {
            do {
                try FileManager.default.removeItem(at: ProjectConfiguration.profileURL(id: id))
                profiles.removeAll { $0.id == id }
            } catch {
                self.error = error.localizedDescription
            }
        }
        if !profiles.contains(where: { $0.id == selection }) { selection = profiles.first?.id }
    }

    func connect() async {
        guard canChangeProfile, let selection else { return }
        busy = true
        defer { busy = false; updateStatus() }
        do {
            let tunnelManager = manager ?? NETunnelProviderManager()
            let configuration = NETunnelProviderProtocol()
            configuration.providerBundleIdentifier = try ProjectConfiguration.providerIdentifier()
            configuration.serverAddress = "Clashi"
            configuration.providerConfiguration = [ProjectConfiguration.currentProfileKey: selection.uuidString]
            tunnelManager.protocolConfiguration = configuration
            tunnelManager.localizedDescription = "Clashi"
            tunnelManager.isEnabled = true
            try await tunnelManager.saveToPreferences()
            try await tunnelManager.loadFromPreferences()
            manager = tunnelManager
            try tunnelManager.connection.startVPNTunnel()
        } catch {
            self.error = error.localizedDescription
        }
    }

    func disconnect() {
        manager?.connection.stopVPNTunnel()
        updateStatus()
    }
}
