import LedgerKit
import SwiftUI

struct SettingsView: View {
    let user: User
    @Environment(AppModel.self) private var model
    @State private var isSigningOut = false

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(spacing: 16) {
                    profileCard
                    statusCard
                    signOutButton
                    Text("Ledger iOS \(appVersion)")
                        .font(.caption)
                        .foregroundStyle(Theme.textTertiary)
                        .padding(.top, 4)
                }
                .padding(.horizontal, 20)
                .padding(.top, 8)
                .padding(.bottom, 40)
            }
            .scrollIndicators(.hidden)
            .background(AuroraBackground())
            .navigationTitle("Settings")
            .toolbarBackground(.hidden, for: .navigationBar)
        }
        .tint(Theme.accent)
    }

    private var profileCard: some View {
        GlassCard {
            HStack(spacing: 16) {
                AssetAvatar(symbol: initials, size: 56)
                VStack(alignment: .leading, spacing: 4) {
                    Text(user.displayName)
                        .font(.title3.weight(.semibold))
                        .foregroundStyle(Theme.textPrimary)
                    Text(user.email)
                        .font(.subheadline)
                        .foregroundStyle(Theme.textSecondary)
                        .lineLimit(1)
                }
                Spacer()
                if user.isAdmin {
                    Text("ADMIN")
                        .font(.caption2.weight(.bold))
                        .foregroundStyle(.white)
                        .padding(.horizontal, 8)
                        .padding(.vertical, 4)
                        .background(Theme.accent, in: .capsule)
                }
            }
        }
    }

    private var statusCard: some View {
        GlassCard {
            VStack(spacing: 14) {
                settingRow(icon: "dot.radiowaves.left.and.right", label: "Live feed") {
                    ConnectionDot(state: model.connection)
                }
                Divider().overlay(Theme.hairline)
                settingRow(icon: "network", label: "Server") {
                    Text(model.client.environment.baseURL.host() ?? "localhost")
                        .font(.subheadline.monospaced())
                        .foregroundStyle(Theme.textSecondary)
                }
                Divider().overlay(Theme.hairline)
                settingRow(icon: "person.text.rectangle", label: "Account ID") {
                    Text(user.id)
                        .font(.caption.monospaced())
                        .foregroundStyle(Theme.textSecondary)
                        .lineLimit(1)
                        .truncationMode(.middle)
                        .frame(maxWidth: 150)
                }
            }
        }
    }

    private var signOutButton: some View {
        Button {
            Task {
                isSigningOut = true
                model.handleSignOut()
                await model.session.logout()
            }
        } label: {
            Group {
                if isSigningOut {
                    ProgressView().tint(Theme.negative)
                } else {
                    Label("Log out", systemImage: "rectangle.portrait.and.arrow.right")
                        .font(.headline.weight(.semibold))
                }
            }
            .foregroundStyle(Theme.negative)
            .frame(maxWidth: .infinity)
            .frame(height: 54)
        }
        .buttonStyle(.glass)
        .buttonBorderShape(.roundedRectangle(radius: Theme.radiusMedium))
        .disabled(isSigningOut)
    }

    private func settingRow(icon: String, label: String, @ViewBuilder trailing: () -> some View)
        -> some View
    {
        HStack(spacing: 12) {
            Image(systemName: icon)
                .font(.system(size: 16, weight: .semibold))
                .foregroundStyle(Theme.accent)
                .frame(width: 24)
            Text(label)
                .font(.subheadline.weight(.medium))
                .foregroundStyle(Theme.textPrimary)
            Spacer()
            trailing()
        }
    }

    private var initials: String {
        user.displayName.isEmpty ? "ME" : String(user.displayName.prefix(1))
    }

    private var appVersion: String {
        Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "0.1.0"
    }
}
