#if DEBUG
    import Foundation

    @MainActor
    public final class ReflexConsole {
        public let model: AppModel

        var authMode = "login"
        var tab = "wallet"
        var selectedAsset: String?
        var assetRange = "1D"

        public init(model: AppModel = AppModel()) {
            self.model = model
        }

        public func bootFixtures() {
            model.seedDemo()
        }

        public func bootSignedOut() {
            model.session.seedSignedOut()
        }

        public var root: IntrospectionNode { AppRootNode(model: model, console: self) }

        public func chain() -> [IntrospectionNode] {
            var nodes: [IntrospectionNode] = [root]
            while let next = nodes[nodes.count - 1].child { nodes.append(next) }
            return nodes
        }

        public func focused() -> IntrospectionNode {
            chain().last ?? root
        }

        func availableActions() -> [IntrospectionAction] {
            var seen = Set<String>()
            var result: [IntrospectionAction] = []
            for node in chain().reversed() {
                for action in node.actions where !seen.contains(action.name) {
                    seen.insert(action.name)
                    result.append(action)
                }
            }
            return result
        }

        public func ls() -> String {
            let node = focused()
            let payload: [String: Any] = [
                "screen": node.name,
                "state": node.state(),
                "actions": availableActions().map { ["name": $0.name, "params": $0.params] },
            ]
            return encode(payload)
        }

        @discardableResult
        public func run(_ actionName: String, args: [String: Any] = [:]) async -> String {
            guard let action = availableActions().first(where: { $0.name == actionName }) else {
                return encode([
                    "error": "unknown action '\(actionName)' on screen '\(focused().name)'"
                ])
            }
            if let failure = await action.perform(args) {
                return encode(["error": failure])
            }
            return ls()
        }

        private func encode(_ object: [String: Any]) -> String {
            let data =
                (try? JSONSerialization.data(
                    withJSONObject: object, options: [.sortedKeys, .prettyPrinted])) ?? Data()
            return String(data: data, encoding: .utf8) ?? "{}"
        }
    }
#endif
