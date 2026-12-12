#if canImport(CryptoKit)
    import AltuneShared
    import CryptoKit

    public struct CryptoKitSha256: Sha256Digest {
        public init() {}

        public func digest(_ bytes: [UInt8]) -> [UInt8] {
            Array(SHA256.hash(data: bytes))
        }
    }

    extension AuthService {
        public init(
            server: any AuthServer,
            store: any SessionStore,
            clock: any WallClock,
            verifiers: any VerifierStore = MemoryVerifierStore(),
            linkHost: AuthLinkHost = .altune,
            telemetry: AccountTelemetry = .silent
        ) {
            self.init(
                server: server,
                store: store,
                clock: clock,
                verifiers: verifiers,
                linkHost: linkHost,
                digest: CryptoKitSha256(),
                telemetry: telemetry
            )
        }
    }
#endif
