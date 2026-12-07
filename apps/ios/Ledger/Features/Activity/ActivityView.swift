import LedgerKit
import SwiftUI

struct ActivityView: View {
    @Environment(AppModel.self) private var model
    private var store: ActivityStore { model.activity }

    private var sections: [ActivitySection] {
        ActivitySection.group(store.transfers)
    }

    var body: some View {
        NavigationStack {
            Group {
                if store.transfers.isEmpty, store.isLoading {
                    loading
                } else if store.transfers.isEmpty {
                    EmptyActivityView()
                } else {
                    feed
                }
            }
            .background(AuroraBackground())
            .navigationTitle("Activity")
            .toolbarBackground(.hidden, for: .navigationBar)
            .refreshable { await store.loadFirst(showSpinner: false) }
        }
        .tint(Theme.accent)
    }

    private var feed: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 0, pinnedViews: .sectionHeaders) {
                ForEach(sections) { section in
                    Section {
                        ForEach(section.transfers) { transfer in
                            ActivityRow(transfer: transfer)
                                .transition(.move(edge: .top).combined(with: .opacity))
                        }
                    } header: {
                        Text(section.title)
                            .font(.footnote.weight(.semibold))
                            .foregroundStyle(Theme.textSecondary)
                            .textCase(.uppercase)
                            .padding(.top, 14)
                            .padding(.bottom, 4)
                    }
                }

                if store.hasMore {
                    ProgressView()
                        .tint(Theme.textSecondary)
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 20)
                        .task { await store.loadMore() }
                }
            }
            .padding(.horizontal, 20)
            .padding(.bottom, 40)
            .animation(Motion.smooth, value: store.transfers.count)
        }
        .scrollIndicators(.hidden)
    }

    private var loading: some View {
        ScrollView {
            VStack(spacing: 0) {
                ForEach(0..<6, id: \.self) { _ in
                    SkeletonRow().padding(.horizontal, 20)
                }
            }
            .padding(.top, 12)
        }
    }
}

struct ActivitySection: Identifiable {
    let day: Date?
    let transfers: [Transfer]

    var id: Date { day ?? .distantPast }

    var title: String {
        guard let day else { return "Pending" }
        let calendar = Calendar.current
        if calendar.isDateInToday(day) { return "Today" }
        if calendar.isDateInYesterday(day) { return "Yesterday" }
        return day.formatted(.dateTime.day().month(.wide))
    }

    static func group(_ transfers: [Transfer]) -> [ActivitySection] {
        let calendar = Calendar.current
        var order: [Date?] = []
        var buckets: [Date?: [Transfer]] = [:]
        for transfer in transfers {
            let day = transfer.date.map { calendar.startOfDay(for: $0) }
            if buckets[day] == nil { order.append(day) }
            buckets[day, default: []].append(transfer)
        }
        return order.map { ActivitySection(day: $0, transfers: buckets[$0] ?? []) }
    }
}

struct EmptyActivityView: View {
    var body: some View {
        VStack(spacing: 14) {
            Image(systemName: "clock.arrow.circlepath")
                .font(.system(size: 36, weight: .semibold))
                .foregroundStyle(Theme.textTertiary)
            Text("No activity yet")
                .font(.title3.weight(.semibold))
                .foregroundStyle(Theme.textPrimary)
            Text("Your transfers will show up here as they happen.")
                .font(.subheadline)
                .foregroundStyle(Theme.textSecondary)
                .multilineTextAlignment(.center)
        }
        .padding(40)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}
