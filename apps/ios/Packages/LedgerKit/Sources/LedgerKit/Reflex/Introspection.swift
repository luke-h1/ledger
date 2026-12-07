import Foundation

@MainActor
public protocol IntrospectionNode {
    var name: String { get }
    func state() -> [String: Any]
    var actions: [IntrospectionAction] { get }
    var child: IntrospectionNode? { get }
}

@MainActor
public struct IntrospectionAction {
    public let name: String
    public let params: [String]
    let perform: @MainActor ([String: Any]) async -> String?

    public init(
        _ name: String, params: [String] = [],
        perform: @escaping @MainActor ([String: Any]) async -> String?
    ) {
        self.name = name
        self.params = params
        self.perform = perform
    }
}

extension IntrospectionNode {
    public func stateJSON() -> String {
        let data =
            (try? JSONSerialization.data(
                withJSONObject: state(), options: [.sortedKeys, .prettyPrinted])) ?? Data()
        return String(data: data, encoding: .utf8) ?? "{}"
    }
}
