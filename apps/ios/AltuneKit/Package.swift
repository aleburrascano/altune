// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "AltuneKit",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [
        .library(name: "AltuneShared", targets: ["AltuneShared"]),
        .library(name: "AltuneAuth", targets: ["AltuneAuth"]),
        .library(name: "AltuneAuthTesting", targets: ["AltuneAuthTesting"]),
        .library(name: "AltuneNetworking", targets: ["AltuneNetworking"]),
    ],
    dependencies: [
        .package(url: "https://github.com/apple/swift-openapi-generator", exact: "1.14.4"),
        .package(url: "https://github.com/apple/swift-openapi-runtime", exact: "1.13.4"),
        .package(url: "https://github.com/apple/swift-openapi-urlsession", exact: "1.4.0"),
        .package(url: "https://github.com/apple/swift-http-types", exact: "1.8.0"),
    ],
    targets: [
        .target(
            name: "AltuneShared"
        ),
        .target(
            name: "AltuneAPI",
            dependencies: [
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ],
            plugins: [
                .plugin(name: "OpenAPIGenerator", package: "swift-openapi-generator")
            ]
        ),
        .target(
            name: "AltuneAuth",
            dependencies: [
                "AltuneAPI",
                "AltuneShared",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
            ],
            exclude: ["README.md"]
        ),
        .target(
            name: "AltuneAuthTesting",
            dependencies: ["AltuneAuth", "AltuneShared"]
        ),
        .target(
            name: "AltuneNetworking",
            dependencies: [
                .product(name: "OpenAPIURLSession", package: "swift-openapi-urlsession")
            ]
        ),
        .testTarget(
            name: "AltuneSharedTests",
            dependencies: ["AltuneShared"]
        ),
        .testTarget(
            name: "AltuneAuthTests",
            dependencies: [
                "AltuneAuth",
                "AltuneAuthTesting",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(
            name: "AltuneNetworkingTests",
            dependencies: ["AltuneNetworking"]
        ),
    ]
)
