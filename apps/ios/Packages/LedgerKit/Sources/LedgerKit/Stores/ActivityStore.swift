import Foundation
import Observation

@MainActor
@Observable
public final class ActivityStore {
    public private(set) var transfers: [Transfer] = []
    public private(set) var isLoading = false
    public private(set) var isLoadingMore = false
    public private(set) var hasMore = true
    public var errorMessage: String?

    private let api: APIClient
    private var cursor: String?
    private var refreshTask: Task<Void, Never>?

    public init(api: APIClient) {
        self.api = api
    }

    public func loadFirst(showSpinner: Bool = true) async {
        if showSpinner, transfers.isEmpty { isLoading = true }
        defer { isLoading = false }
        do {
            let page = try await api.transfers(cursor: nil)
            transfers = page.data
            cursor = page.pagination?.nextCursor
            hasMore = page.pagination?.hasMore ?? false
            errorMessage = nil
        } catch let error as APIError {
            errorMessage = error.message
        } catch is CancellationError {
        } catch {
            errorMessage = "Could not load activity."
        }
    }

    public func loadMore() async {
        guard hasMore, !isLoadingMore, let cursor else { return }
        isLoadingMore = true
        defer { isLoadingMore = false }
        guard let page = try? await api.transfers(cursor: cursor) else { return }
        let known = Set(transfers.map(\.id))
        transfers.append(contentsOf: page.data.filter { !known.contains($0.id) })
        self.cursor = page.pagination?.nextCursor
        hasMore = page.pagination?.hasMore ?? false
    }

    #if DEBUG
        public func seed(_ transfers: [Transfer]) {
            self.transfers = transfers
            hasMore = false
        }
    #endif

    func handle(_ event: UserEvent) {
        guard event.type.hasPrefix("ledger.") || event.type.hasPrefix("withdrawal.") else { return }
        refreshTask?.cancel()
        refreshTask = Task { [weak self] in
            try? await Task.sleep(nanoseconds: 300_000_000)
            guard !Task.isCancelled else { return }
            await self?.loadFirst(showSpinner: false)
        }
    }
}
