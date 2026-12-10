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
        /// The app's way in: PKCE hashes with CryptoKit.
        public init(
            server: any AuthServer,
            store: any SessionStore,
            clock: any WallClock,
            verifiers: any VerifierStore = MemoryVerifierStore(),
            linkHost: AuthLinkHost = .altune
        ) {
            self.init(
                server: server,
                store: store,
                clock: clock,
                verifiers: verifiers,
                linkHost: linkHost,
                digest: CryptoKitSha256()
            )
        }
    }
#endif
