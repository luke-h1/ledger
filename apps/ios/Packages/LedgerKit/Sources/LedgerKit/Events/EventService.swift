import Foundation

public enum ConnectionState: Sendable, Equatable {
    case connecting
    case connected
    case disconnected
}

public actor EventService {
    private let api: APIClient
    private let environment: APIEnvironment
    private let session: URLSession

    private var runner: Task<Void, Never>?
    private var socket: URLSessionWebSocketTask?

    private let (eventStream, eventContinuation) = AsyncStream.makeStream(of: UserEvent.self)
    private let (stateStream, stateContinuation) = AsyncStream.makeStream(of: ConnectionState.self)

    public nonisolated var events: AsyncStream<UserEvent> { eventStream }
    public nonisolated var state: AsyncStream<ConnectionState> { stateStream }

    init(api: APIClient, environment: APIEnvironment, session: URLSession) {
        self.api = api
        self.environment = environment
        self.session = session
    }

    public func start() {
        guard runner == nil else { return }
        runner = Task { await self.runLoop() }
    }

    public func stop() {
        runner?.cancel()
        runner = nil
        socket?.cancel(with: .goingAway, reason: nil)
        socket = nil
        stateContinuation.yield(.disconnected)
    }

    private func runLoop() async {
        var attempt = 0
        while !Task.isCancelled {
            stateContinuation.yield(.connecting)
            do {
                let ticket = try await api.eventTicket()
                try await pump(ticket: ticket.ticket)
                attempt = 0
            } catch is CancellationError {
                break
            } catch {
                stateContinuation.yield(.disconnected)
            }
            if Task.isCancelled { break }
            let seconds = min(8.0, pow(2.0, Double(attempt))) + Double.random(in: 0...0.5)
            attempt += 1
            try? await Task.sleep(nanoseconds: UInt64(seconds * 1_000_000_000))
        }
        stateContinuation.yield(.disconnected)
    }

    private func pump(ticket: String) async throws {
        let socket = session.webSocketTask(with: socketURL(ticket: ticket))
        self.socket = socket
        socket.resume()
        stateContinuation.yield(.connected)
        defer {
            socket.cancel(with: .goingAway, reason: nil)
            if self.socket === socket { self.socket = nil }
        }
        while !Task.isCancelled {
            let message = try await socket.receive()
            switch message {
            case .string(let text):
                yield(text: text)
            case .data(let data):
                if let text = String(data: data, encoding: .utf8) { yield(text: text) }
            @unknown default:
                break
            }
        }
    }

    private func yield(text: String) {
        guard let data = text.data(using: .utf8),
            let event = try? JSONCoding.decoder().decode(UserEvent.self, from: data)
        else {
            return
        }
        eventContinuation.yield(event)
    }

    private func socketURL(ticket: String) -> URL {
        var components = URLComponents(url: environment.baseURL, resolvingAgainstBaseURL: false)!
        components.scheme = environment.websocketScheme
        components.path = "/v1/events/stream"
        components.queryItems = [.init(name: "ticket", value: ticket)]
        return components.url!
    }
}
