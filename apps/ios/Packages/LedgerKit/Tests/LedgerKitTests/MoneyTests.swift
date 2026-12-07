import Testing

@testable import LedgerKit

struct MoneyTests {
    @Test func parsesDecimalString() {
        #expect(Money(string: "12.34")?.description == "12.34")
        #expect(Money(string: "-0.000500")?.description == "-0.0005")
        #expect(Money(string: "  1000 ")?.description == "1000")
    }

    @Test func rejectsNonNumeric() {
        #expect(Money(string: "") == nil)
        #expect(Money(string: "abc") == nil)
        #expect(Money(string: "1.2.3") == nil)
    }

    @Test func addsWithoutBinaryFloatError() {
        let sum = Money(string: "0.1")! + Money(string: "0.2")!
        #expect(sum.description == "0.3")
    }
}
