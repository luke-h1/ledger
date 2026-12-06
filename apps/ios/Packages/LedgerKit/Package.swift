// swift-tools-version:6.0
import PackageDescription

let package = Package(
    name: "LedgerKit",
    platforms: [.iOS(.v18), .macOS(.v14)],
    products: [
        .library(name: "LedgerKit", targets: ["LedgerKit"]),
        .executable(name: "ledger-reflex", targets: ["ledger-reflex"]),
    ],
    targets: [
        .target(
            name: "LedgerKit",
            swiftSettings: [
                .swiftLanguageMode(.v6),
                .enableUpcomingFeature("MemberImportVisibility"),
            ]
        ),
        .executableTarget(
            name: "ledger-reflex",
            dependencies: ["LedgerKit"],
            swiftSettings: [
                .swiftLanguageMode(.v6)
            ]
        ),
        .testTarget(
            name: "LedgerKitTests",
            dependencies: ["LedgerKit"],
            swiftSettings: [
                .swiftLanguageMode(.v6)
            ]
        ),
    ]
)
