import Foundation
import Observation

@MainActor
@Observable
public final class SessionStore {
    public enum Phase: Equatable, Sendable {
        case bootstrapping
        case signedOut
        case signedIn(User)
    }

    public private(set) var phase: Phase = .bootstrapping
    public var isSubmitting = false
    public var errorMessage: String?

    private let client: LedgerClient
    private var authEventsTask: Task<Void, Never>?

    public init(client: LedgerClient) {
        self.client = client
    }

    public var user: User? {
        if case .signedIn(let user) = phase { return user }
        return nil
    }

    public func bootstrap() async {
        observeAuthEvents()
        if let cached = await client.auth.restore() {
            phase = .signedIn(cached)
            await client.events.start()
            if await client.auth.refresh() == false { return }
        } else {
            phase = .signedOut
        }
    }

    public func login(email: String, password: String) async {
        await submit { try await self.client.auth.login(email: email, password: password) }
    }

    public func signup(email: String, password: String, displayName: String) async {
        let name = displayName.trimmingCharacters(in: .whitespaces)
        await submit {
            try await self.client.auth.signup(
                email: email, password: password, displayName: name.isEmpty ? nil : name)
        }
    }

    public func logout() async {
        await client.events.stop()
        await client.auth.logout()
    }

    private func submit(_ action: @escaping @Sendable () async throws -> User) async {
        isSubmitting = true
        errorMessage = nil
        defer { isSubmitting = false }
        do {
            _ = try await action()
        } catch let error as APIError {
            errorMessage = error.message
        } catch {
            errorMessage = "Something went wrong. Please try again."
        }
    }

    #if DEBUG
        public func seedSignedIn(_ user: User) {
            phase = .signedIn(user)
            errorMessage = nil
        }

        public func seedSignedOut() {
            phase = .signedOut
            errorMessage = nil
        }
    #endif

    private func observeAuthEvents() {
        guard authEventsTask == nil else { return }
        authEventsTask = Task { [weak self, events = client.auth.events] in
            for await event in events {
                guard let self else { return }
                switch event {
                case .signedIn(let user):
                    self.phase = .signedIn(user)
                    self.errorMessage = nil
                    await self.client.events.start()
                case .signedOut:
                    self.phase = .signedOut
                    await self.client.events.stop()
                }
            }
        }
    }
}
