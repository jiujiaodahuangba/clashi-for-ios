import Foundation
import SwiftUI
import UniformTypeIdentifiers

private final class HTTPSRedirects: NSObject, URLSessionTaskDelegate {
    func urlSession(
        _ session: URLSession,
        task: URLSessionTask,
        willPerformHTTPRedirection response: HTTPURLResponse,
        newRequest request: URLRequest,
        completionHandler: @escaping @Sendable (URLRequest?) -> Void
    ) {
        completionHandler(request.url?.scheme?.lowercased() == "https" ? request : nil)
    }
}

struct ImportView: View {
    let onSave: (TunnelProfile) throws -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var core: CoreKind = .mihomo
    @State private var name = ""
    @State private var address = ""
    @State private var showPicker = false
    @State private var importing = false
    @State private var error: String?

    var body: some View {
        NavigationStack {
            Form {
                Section("配置") {
                    Picker("内核", selection: $core) {
                        ForEach(CoreKind.allCases) { Text($0.title).tag($0) }
                    }
                    TextField("配置名称（可选）", text: $name)
                    Text(core.format).foregroundStyle(.secondary)
                }
                Section("来源") {
                    Button("选取本地文件") { showPicker = true }
                    TextField("HTTPS 订阅地址", text: $address)
                        .keyboardType(.URL)
                        .textContentType(.URL)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                    Button("下载并导入") { Task { await download() } }
                        .disabled(address.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                }
                if importing { ProgressView("正在下载") }
                if let error { Text(error).foregroundStyle(.red) }
            }
            .disabled(importing)
            .interactiveDismissDisabled(importing)
            .navigationTitle("导入配置")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") { dismiss() }.disabled(importing)
                }
            }
            .fileImporter(isPresented: $showPicker, allowedContentTypes: [UTType(filenameExtension: "yaml") ?? .plainText, UTType(filenameExtension: "yml") ?? .plainText, .json, .plainText]) { result in
                do {
                    let url = try result.get()
                    let access = url.startAccessingSecurityScopedResource()
                    defer { if access { url.stopAccessingSecurityScopedResource() } }
                    let values = try url.resourceValues(forKeys: [.isRegularFileKey, .fileSizeKey])
                    guard values.isRegularFile == true else { throw ConfigurationError.invalidText }
                    guard (values.fileSize ?? 0) <= ProjectConfiguration.maximumProfileBytes else {
                        throw ConfigurationError.tooLarge
                    }
                    let file = try FileHandle(forReadingFrom: url)
                    defer { try? file.close() }
                    let data = try file.read(upToCount: ProjectConfiguration.maximumProfileBytes + 1) ?? Data()
                    try save(data, fallback: url.deletingPathExtension().lastPathComponent)
                } catch {
                    self.error = error.localizedDescription
                }
            }
        }
    }

    private func save(_ data: Data, fallback: String) throws {
        let title = name.trimmingCharacters(in: .whitespacesAndNewlines)
        try onSave(TunnelProfile.importData(data, name: title.isEmpty ? fallback : title, core: core))
        dismiss()
    }

    @MainActor
    private func download() async {
        guard let remote = URL(string: address.trimmingCharacters(in: .whitespacesAndNewlines)),
              remote.scheme?.lowercased() == "https", remote.host?.isEmpty == false,
              remote.user == nil, remote.password == nil else {
            error = ConfigurationError.invalidURL.localizedDescription
            return
        }
        importing = true
        error = nil
        defer { importing = false }
        let settings = URLSessionConfiguration.ephemeral
        settings.timeoutIntervalForRequest = 15
        settings.timeoutIntervalForResource = 30
        let session = URLSession(configuration: settings, delegate: HTTPSRedirects(), delegateQueue: nil)
        defer { session.invalidateAndCancel() }
        do {
            var request = URLRequest(url: remote)
            request.setValue(core.rawValue, forHTTPHeaderField: "User-Agent")
            let (bytes, response) = try await session.bytes(for: request)
            guard let http = response as? HTTPURLResponse, (200..<300).contains(http.statusCode) else {
                throw ConfigurationError.remoteResponse
            }
            let limit = ProjectConfiguration.maximumProfileBytes
            guard response.expectedContentLength <= Int64(limit) else { throw ConfigurationError.tooLarge }
            var data = Data()
            for try await byte in bytes {
                guard data.count < limit else { throw ConfigurationError.tooLarge }
                data.append(byte)
            }
            try save(data, fallback: remote.host ?? core.title)
        } catch let issue as ConfigurationError {
            error = issue.localizedDescription
        } catch {
            self.error = ConfigurationError.remoteResponse.localizedDescription
        }
    }
}
