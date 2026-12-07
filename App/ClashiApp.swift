import Combine
import Foundation
import NetworkExtension
import SwiftUI

@main
struct ClashiApp: App {
    var body: some Scene {
        WindowGroup { Dashboard() }
    }
}

private struct Dashboard: View {
    @StateObject private var model = TunnelModel()
    @State private var showImport = false

    var body: some View {
        NavigationStack {
            dashboardContent
                .sheet(isPresented: $showImport) {
                    ImportView(onSave: { try model.save($0) })
                }
                .task { await model.load() }
                .onReceive(NotificationCenter.default.publisher(for: .NEVPNStatusDidChange)) { _ in
                    model.updateStatus()
                }
                .onChange(of: model.status) { oldStatus, newStatus in
                    if oldStatus != .invalid && oldStatus != .disconnecting && newStatus == .disconnected {
                        Task { await model.showDisconnectError() }
                    }
                }
                .alert("Clashi", isPresented: errorPresented) {
                    Button("关闭") { model.error = nil }
                } message: {
                    Text(model.error ?? "")
                }
        }
    }

    private var dashboardContent: some View {
        let content: () -> ImportToolbarContent = {
            ImportToolbarContent(showImport: $showImport)
        }
        return profileList
            .navigationTitle("Clashi")
            .toolbar(content: content)
    }

    private var profileList: some View {
        List {
            Section("VPN") {
                LabeledContent("状态", value: statusText)
                if model.canChangeProfile {
                    Button("连接") { Task { await model.connect() } }
                        .disabled(model.selection == nil)
                } else {
                    Button("断开", role: .destructive) { model.disconnect() }
                        .disabled(model.status == .disconnecting || model.busy)
                }
            }
            Section("配置") {
                if model.profiles.isEmpty {
                    Text("导入一份 Mihomo YAML 或 sing-box JSON 配置。")
                        .foregroundStyle(.secondary)
                }
                ForEach(model.profiles) { profile in
                    Button {
                        model.selection = profile.id
                    } label: {
                        HStack {
                            VStack(alignment: .leading) {
                                Text(profile.name).foregroundStyle(.primary)
                                Text(profile.core.title).font(.caption).foregroundStyle(.secondary)
                            }
                            Spacer()
                            if model.selection == profile.id { Image(systemName: "checkmark.circle.fill") }
                        }
                    }
                    .disabled(!model.canChangeProfile)
                }
                .onDelete(perform: model.canChangeProfile ? { model.delete($0) } : nil)
            }
        }
    }

    private var errorPresented: Binding<Bool> {
        Binding(
            get: { model.error != nil },
            set: { if !$0 { model.error = nil } }
        )
    }

    private var statusText: String {
        if model.busy { return "正在配置" }
        switch model.status {
        case .invalid, .disconnected: return "未连接"
        case .connecting: return "正在连接"
        case .connected: return "已连接"
        case .reasserting: return "正在重新连接"
        case .disconnecting: return "正在断开"
        @unknown default: return "未知"
        }
    }
}

private struct ImportToolbarContent: ToolbarContent {
    @Binding var showImport: Bool

    var body: some ToolbarContent {
        ToolbarItem(placement: .primaryAction) {
            Button {
                showImport = true
            } label: {
                Label("导入", systemImage: "plus")
            }
        }
    }
}
