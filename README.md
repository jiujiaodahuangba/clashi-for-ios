# Clashi for iOS

Clashi 的独立 iPhone 和 iPad 客户端，面向 iOS 17 及以上。SwiftUI 主应用管理配置，Packet Tunnel 扩展嵌入 Mihomo 和 sing-box。选择配置时会选择对应内核，切换配置前先断开当前 VPN。

## 导入和连接

| 内核 | 导入格式 |
| --- | --- |
| Mihomo | Clash / Mihomo YAML 文件，或返回该格式的 HTTPS 订阅 |
| sing-box | sing-box JSON 文件，或返回该格式的 HTTPS 订阅 |

点击「导入」，选择内核和配置来源。回到主界面选中配置，再点击「连接」并批准系统 VPN 授权。已导入的配置保存在 App Group 容器，下载地址只用于本次导入。

两种内核都使用 iOS 创建的 TUN，按配置执行出站和分流。应用在运行时设置 TUN 入站和 DNS 捕获规则。桌面监听端口和控制器设置不会导入。需要不同内核格式时分别准备对应的配置。

## 生成 Xcode 工程

在 Mac 上准备 Xcode、Go 1.26 或更新版本、XcodeGen。Xcode 的 Command Line Tools 需指向完整的 Xcode 安装。工程固定 Mihomo v1.19.34 和 sing-box v1.14.7。

从工程目录运行以下命令。

~~~bash
bash scripts/prepare-ios.sh
open Clashi.xcodeproj
~~~

脚本获取固定版本的 Go 绑定工具、运行 Go 测试、生成静态 XCFramework 和 Xcode 工程。生成的框架只包含真机目标。

## 自用签名和 IPA

1. 在 Apple 开发者账户中为主应用及 Packet Tunnel 扩展注册不同的 Bundle ID，开启 Network Extensions 和同一个 App Group。签名团队和描述文件必须支持这两项能力。[Apple iOS 签名能力表](https://developer.apple.com/help/account/reference/supported-capabilities-ios/)
2. 在 `Local.xcconfig` 填写 `DEVELOPMENT_TEAM` 和唯一的 `CLASHI_BUNDLE_ID`。扩展 ID 为主应用 ID 加 `.PacketTunnel`，App Group 默认使用 `group.` 加主应用 ID。
3. 在 Xcode 选择已登记的 iPhone 或 iPad，点 Run 即可开发安装。需要 IPA 时运行 `bash scripts/archive-ios.sh`，再在 Xcode 的 Archives 中选择适用于已登记设备的 **Debugging** 或 **Release Testing** 导出方式。已有本团队的 `ExportOptions.plist` 时，可以把它作为脚本的第一个参数直接导出到 `.build/ipa/`。[Apple 真机分发文档](https://developer.apple.com/documentation/xcode/distributing-apps-to-your-development-devices)

## 真机验收

- 各导入一份 `Examples/` 中的直连样例，分别连接，确认网页能加载且 DNS 正常。样例用于验证隧道。
- 换成各内核的实际代理配置，核对预期出口和分流，再断开并切换到另一个内核。
- 测试前后台、锁屏及 Wi-Fi 与蜂窝切换。大量规则和节点应在目标机型上检查 VPN 扩展的内存表现。
- 本版提供配置级内核切换。订阅定时刷新、跨内核配置转换和运行中节点切换属于桌面版功能范围。

项目通过 [Network Extension](https://developer.apple.com/documentation/networkextension/packet-tunnel-provider) 接入 iOS VPN。内核源码及其授权见 [Mihomo](https://github.com/MetaCubeX/mihomo) 和 [sing-box](https://github.com/SagerNet/sing-box)。
