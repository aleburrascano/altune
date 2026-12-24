// swift-tools-version: 6.2
import PackageDescription

let package = Package(
    name: "AltuneKit",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [
        .library(name: "AltuneShared", targets: ["AltuneShared"]),
        .library(name: "AltuneIcons", targets: ["AltuneIcons"]),
        .library(name: "AltuneStrings", targets: ["AltuneStrings"]),
        .library(name: "AltuneAuth", targets: ["AltuneAuth"]),
        .library(name: "AltuneAuthTesting", targets: ["AltuneAuthTesting"]),
        .library(name: "AltuneNetworking", targets: ["AltuneNetworking"]),
        .library(name: "AltuneSearch", targets: ["AltuneSearch"]),
        .library(name: "AltuneSearchTesting", targets: ["AltuneSearchTesting"]),
        .library(name: "AltuneLibrary", targets: ["AltuneLibrary"]),
        .library(name: "AltuneLibraryTesting", targets: ["AltuneLibraryTesting"]),
        .library(name: "AltuneTestSupport", targets: ["AltuneTestSupport"]),
        .library(name: "AltuneDownload", targets: ["AltuneDownload"]),
        .library(name: "AltuneDownloadTesting", targets: ["AltuneDownloadTesting"]),
        .library(name: "AltunePlayback", targets: ["AltunePlayback"]),
        .library(name: "AltunePlaybackTesting", targets: ["AltunePlaybackTesting"]),
        .library(name: "AltuneTelemetry", targets: ["AltuneTelemetry"]),
        .library(name: "AltuneTelemetryTesting", targets: ["AltuneTelemetryTesting"]),
        .library(name: "AltuneOffline", targets: ["AltuneOffline"]),
        .library(name: "AltuneOfflineTesting", targets: ["AltuneOfflineTesting"]),
        .library(name: "AltunePlayerWiring", targets: ["AltunePlayerWiring"]),
    ],
    dependencies: [
        .package(url: "https://github.com/apple/swift-openapi-runtime", exact: "1.13.4"),
        .package(url: "https://github.com/apple/swift-openapi-urlsession", exact: "1.4.0"),
        .package(url: "https://github.com/apple/swift-http-types", exact: "1.8.0"),
    ],
    targets: [
        .target(
            name: "AltuneStrings"
        ),
        .target(
            name: "AltuneShared",
            dependencies: ["AltuneStrings"]
        ),
        .target(
            name: "AltuneIcons"
        ),
        .target(
            name: "AltuneAPI",
            dependencies: [
                "AltuneShared",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ],
            exclude: ["openapi.json", "openapi-generator-config.yaml"]
        ),
        .target(
            name: "AltuneAuth",
            dependencies: [
                "AltuneAPI",
                "AltuneShared",
                "AltuneStrings",
                "AltuneTelemetry",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
            ],
            exclude: ["README.md", "CLAUDE.md"]
        ),
        .target(
            name: "AltuneAuthTesting",
            dependencies: [
                "AltuneAuth",
                "AltuneShared",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .target(
            name: "AltuneNetworking",
            dependencies: [
                "AltuneShared",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "OpenAPIURLSession", package: "swift-openapi-urlsession"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .target(
            name: "AltuneTestCases"
        ),
        .target(
            name: "AltuneSearch",
            dependencies: [
                "AltuneAPI",
                "AltuneShared",
                "AltuneStrings",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
            ],
            exclude: ["README.md", "CLAUDE.md"]
        ),
        .target(
            name: "AltuneLibrary",
            dependencies: [
                "AltuneAPI",
                "AltuneShared",
                "AltuneStrings",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ],
            exclude: ["README.md", "CLAUDE.md"]
        ),
        .target(
            name: "AltuneTestSupport",
            dependencies: ["AltuneAuthTesting"]
        ),
        .target(
            name: "AltuneSearchTesting",
            dependencies: ["AltuneSearch", "AltuneShared", "AltuneTestSupport"]
        ),
        .target(
            name: "AltuneLibraryTesting",
            dependencies: ["AltuneLibrary", "AltuneShared", "AltuneTestSupport"]
        ),
        .target(
            name: "AltuneDownload",
            dependencies: [
                "AltuneAPI",
                "AltuneShared",
                "AltuneStrings",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
            ],
            exclude: ["README.md", "CLAUDE.md"]
        ),
        .target(
            name: "AltuneDownloadTesting",
            dependencies: [
                "AltuneAPI",
                "AltuneDownload",
                "AltuneShared",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
            ]
        ),
        .target(
            name: "AltunePlayback",
            dependencies: [
                "AltuneAPI",
                "AltuneShared",
                "AltuneStrings",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
            ],
            exclude: ["README.md", "CLAUDE.md"]
        ),
        .target(
            name: "AltunePlaybackTesting",
            dependencies: ["AltunePlayback", "AltuneShared", "AltuneTestSupport"]
        ),
        .target(
            name: "AltuneTelemetry",
            dependencies: [
                "AltuneAPI",
                "AltuneShared",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ],
            exclude: ["README.md", "CLAUDE.md"]
        ),
        .target(
            name: "AltuneTelemetryTesting",
            dependencies: ["AltuneTelemetry", "AltuneShared", "AltuneTestSupport"]
        ),
        .target(
            name: "AltunePlayerWiring",
            dependencies: [
                "AltuneDownload",
                "AltuneLibrary",
                "AltuneOffline",
                "AltunePlayback",
                "AltuneSearch",
                "AltuneTelemetry",
                "AltuneShared",
                "AltuneStrings",
            ]
        ),
        .target(
            name: "AltuneOffline",
            dependencies: ["AltunePlayback", "AltuneShared", "AltuneStrings"],
            exclude: ["README.md", "CLAUDE.md"]
        ),
        .target(
            name: "AltuneOfflineTesting",
            dependencies: ["AltuneOffline", "AltunePlayback", "AltuneShared", "AltuneTestSupport"]
        ),
        .testTarget(
            name: "AltuneSharedTests",
            dependencies: ["AltuneShared"]
        ),
        .testTarget(
            name: "AltuneIconsTests",
            dependencies: ["AltuneIcons"]
        ),
        .testTarget(
            name: "AltuneAPITests",
            dependencies: [
                "AltuneAPI",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(
            name: "AltuneAuthTests",
            dependencies: [
                "AltuneAPI",
                "AltuneAuth",
                "AltuneAuthTesting",
                "AltuneShared",
                "AltuneTelemetry",
                "AltuneTestCases",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(
            name: "AltuneNetworkingTests",
            dependencies: [
                "AltuneAPI",
                "AltuneNetworking",
                "AltuneShared",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(
            name: "AltuneTestCasesTests",
            dependencies: ["AltuneTestCases"]
        ),
        .testTarget(
            name: "AltuneSearchTests",
            dependencies: [
                "AltuneAPI",
                "AltuneSearch",
                "AltuneSearchTesting",
                "AltuneTestSupport",
                "AltuneAuthTesting",
                "AltuneShared",
                "AltuneStrings",
                "AltuneTestCases",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(
            name: "AltuneLibraryTests",
            dependencies: [
                "AltuneAPI",
                "AltuneLibrary",
                "AltuneLibraryTesting",
                "AltuneTestSupport",
                "AltuneAuthTesting",
                "AltuneShared",
                "AltuneTestCases",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(
            name: "AltuneDownloadTests",
            dependencies: [
                "AltuneAPI",
                "AltuneDownload",
                "AltuneDownloadTesting",
                "AltuneShared",
                "AltuneTestCases",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(
            name: "AltunePlaybackTests",
            dependencies: [
                "AltuneAPI",
                "AltunePlayback",
                "AltunePlaybackTesting",
                "AltuneTestSupport",
                "AltuneAuthTesting",
                "AltuneShared",
                "AltuneTestCases",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(
            name: "AltuneTelemetryTests",
            dependencies: [
                "AltuneAPI",
                "AltuneTelemetry",
                "AltuneTelemetryTesting",
                "AltuneTestSupport",
                "AltuneAuthTesting",
                "AltuneShared",
                "AltuneTestCases",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(
            name: "AltunePlayerWiringTests",
            dependencies: [
                "AltuneDownload",
                "AltuneDownloadTesting",
                "AltuneLibrary",
                "AltuneLibraryTesting",
                "AltuneOffline",
                "AltunePlayerWiring",
                "AltunePlayback",
                "AltunePlaybackTesting",
                "AltuneSearch",
                "AltuneSearchTesting",
                "AltuneTelemetry",
                "AltuneTelemetryTesting",
                "AltuneTestSupport",
                "AltuneAuthTesting",
                "AltuneShared",
            ]
        ),
        .testTarget(
            name: "AltuneOfflineTests",
            dependencies: [
                "AltuneOffline",
                "AltuneOfflineTesting",
                "AltunePlayback",
                "AltunePlaybackTesting",
                "AltuneTestSupport",
                "AltuneAuthTesting",
                "AltuneShared",
            ],
            resources: [.copy("Cases")]
        ),
    ]
)
