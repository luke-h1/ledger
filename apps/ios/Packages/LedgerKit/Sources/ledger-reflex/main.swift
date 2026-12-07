import Foundation
import LedgerKit

// A headless REPL over stdin/stdout that drives the Ledger app with no
// simulator, after Shopify's Reflex (shopify.engineering/reflex). Build and run:
//   swift run ledger-reflex
// Commands:
//   ls                      - print the focused screen: state + actions
//   do <action> [json]      - run an action, e.g. `do open-asset {"assetId":"btc"}`
//   boot fixtures|signedout - reseed the app
//   quit

@main
struct ReflexCLI {
    @MainActor
    static func main() async {
        #if DEBUG
            let console = ReflexConsole()
            console.bootFixtures()
            FileHandle.standardError.write(
                Data(
                    "ledger-reflex ready. Commands: ls | do <action> [json] | boot <fixtures|signedout> | quit\n"
                        .utf8))
            print(console.ls())

            while let line = readLine(strippingNewline: true) {
                let trimmed = line.trimmingCharacters(in: .whitespaces)
                guard !trimmed.isEmpty else { continue }
                let parts = trimmed.split(separator: " ", maxSplits: 1).map(String.init)
                let command = parts[0]
                let rest = parts.count > 1 ? parts[1] : ""

                switch command {
                case "quit", "exit":
                    return
                case "ls":
                    print(console.ls())
                case "boot":
                    if rest == "signedout" {
                        console.bootSignedOut()
                    } else {
                        console.bootFixtures()
                    }
                    print(console.ls())
                case "do":
                    let actionParts = rest.split(separator: " ", maxSplits: 1).map(String.init)
                    let action = actionParts.first ?? ""
                    let args = actionParts.count > 1 ? parseJSON(actionParts[1]) : [:]
                    print(await console.run(action, args: args))
                default:
                    print(#"{"error":"unknown command '\#(command)'"}"#)
                }
            }
        #else
            FileHandle.standardError.write(
                Data("ledger-reflex is a DEBUG-only tool. Build without -c release.\n".utf8))
        #endif
    }

    static func parseJSON(_ string: String) -> [String: Any] {
        guard let data = string.data(using: .utf8),
            let object = try? JSONSerialization.jsonObject(with: data) as? [String: Any]
        else {
            return [:]
        }
        return object
    }
}
