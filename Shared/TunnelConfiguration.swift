import Foundation

enum CoreKind: String, Codable, CaseIterable, Hashable, Identifiable {
    case mihomo, singBox = "sing-box"

    var id: Self { self }

    var title: String {
        switch self {
        case .mihomo: "Mihomo"
        case .singBox: "sing-box"
        }
    }

    var format: String {
        switch self {
        case .mihomo: "Clash / Mihomo YAML"
        case .singBox: "sing-box JSON"
        }
    }
}

enum ProjectConfiguration {
    static let maximumProfileBytes = 2 * 1024 * 1024
    static let currentProfileKey = "profileID"

    static func appGroupContainer() throws -> URL {
        guard
            let group = Bundle.main.object(forInfoDictionaryKey: "ClashiAppGroup") as? String,
            let directory = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: group)
        else { throw ConfigurationError.appGroup }
        return directory
    }

    static func providerIdentifier() throws -> String {
        guard let identifier = Bundle.main.object(forInfoDictionaryKey: "ClashiProviderIdentifier") as? String,
              !identifier.isEmpty
        else { throw ConfigurationError.providerIdentifier }
        return identifier
    }

    static func profileURL(id: UUID) throws -> URL {
        try appGroupContainer().appendingPathComponent("Profiles", isDirectory: true)
            .appendingPathComponent(id.uuidString).appendingPathExtension("json")
    }

    static func runtimeDirectory(for core: CoreKind) throws -> URL {
        try appGroupContainer().appendingPathComponent("Runtime", isDirectory: true)
            .appendingPathComponent(core.rawValue, isDirectory: true)
    }
}

struct TunnelProfile: Codable, Identifiable {
    var id = UUID()
    let name: String
    let core: CoreKind
    let configuration: String

    static func importData(_ data: Data, name: String, core: CoreKind) throws -> Self {
        guard data.count <= ProjectConfiguration.maximumProfileBytes else { throw ConfigurationError.tooLarge }
        guard let config = String(data: data, encoding: .utf8),
              !config.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        else { throw ConfigurationError.invalidText }
        if core == .singBox {
            guard (try? JSONSerialization.jsonObject(with: data)) is [String: Any] else {
                throw ConfigurationError.invalidJSON
            }
        }
        return Self(name: name, core: core, configuration: config)
    }

    static func load(id: UUID) throws -> Self {
        try JSONDecoder().decode(Self.self, from: Data(contentsOf: ProjectConfiguration.profileURL(id: id)))
    }

    func save() throws {
        let url = try ProjectConfiguration.profileURL(id: id)
        try FileManager.default.createDirectory(at: url.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(self).write(to: url, options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])
    }
}

enum ConfigurationError: LocalizedError {
    case appGroup, providerIdentifier, profileMissing, tooLarge, invalidText, invalidJSON, remoteResponse, invalidURL

    var errorDescription: String? {
        switch self {
        case .appGroup: "无法访问共享目录，请检查 App Group 和签名。"
        case .providerIdentifier: "缺少 VPN 扩展的 Bundle ID。"
        case .profileMissing: "请选择一份代理配置。"
        case .tooLarge: "配置文件超过 2 MiB。"
        case .invalidText: "配置为空或不是 UTF-8 文本。"
        case .invalidJSON: "sing-box 配置需要是 JSON 对象。"
        case .remoteResponse: "订阅下载失败，请检查网络和订阅地址。"
        case .invalidURL: "请输入有效的 HTTPS 订阅地址。"
        }
    }
}
