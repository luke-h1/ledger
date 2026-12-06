import Testing
@testable import LedgerKit

@Test func versionIsSet() {
    #expect(!LedgerKit.version.isEmpty)
}
