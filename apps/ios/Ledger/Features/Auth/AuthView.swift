import LedgerKit
import SwiftUI

struct AuthView: View {
    @Environment(AppModel.self) private var model

    enum Mode {
        case login, signup

        var title: String { self == .login ? "Welcome back" : "Create your account" }
        var cta: String { self == .login ? "Log in" : "Create account" }
        var toggle: String { self == .login ? "Create an account" : "Have an account? Log in" }
    }

    @State private var mode: Mode = .login
    @State private var email = ""
    @State private var password = ""
    @State private var displayName = ""
    @State private var appeared = false

    private var canSubmit: Bool {
        email.contains("@") && password.count >= 8 && (mode == .login || !displayName.isEmpty)
    }

    var body: some View {
        ScrollView {
            VStack(spacing: 28) {
                header
                form
                footer
            }
            .padding(24)
            .frame(maxWidth: .infinity)
        }
        .scrollDismissesKeyboard(.interactively)
        .safeAreaPadding(.top, 40)
        .onAppear { withAnimation(Motion.smooth.delay(0.1)) { appeared = true } }
    }

    private var header: some View {
        VStack(spacing: 18) {
            LedgerMark(size: 64)
            VStack(spacing: 6) {
                Text(mode.title)
                    .font(.title.weight(.bold))
                    .foregroundStyle(Theme.textPrimary)
                    .contentTransition(.numericText())
                Text("Your custodial wallet, live to the second.")
                    .font(.subheadline)
                    .foregroundStyle(Theme.textSecondary)
            }
            .multilineTextAlignment(.center)
        }
        .opacity(appeared ? 1 : 0)
        .offset(y: appeared ? 0 : 16)
    }

    private var form: some View {
        VStack(spacing: 12) {
            if mode == .signup {
                LedgerTextField(
                    title: "Display name", systemImage: "person.fill", text: $displayName,
                    contentType: .name
                )
                .transition(
                    .asymmetric(
                        insertion: .push(from: .top).combined(with: .opacity),
                        removal: .push(from: .bottom).combined(with: .opacity)
                    ))
            }
            LedgerTextField(
                title: "Email", systemImage: "envelope.fill", text: $email,
                contentType: .emailAddress, keyboard: .emailAddress)
            LedgerTextField(
                title: "Password", systemImage: "lock.fill", text: $password, isSecure: true,
                contentType: mode == .login ? .password : .newPassword)

            if let error = model.session.errorMessage {
                Text(error)
                    .font(.footnote.weight(.medium))
                    .foregroundStyle(Theme.negative)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .transition(.opacity.combined(with: .move(edge: .top)))
            }

            PrimaryButton(
                title: mode.cta,
                systemImage: "arrow.right",
                isLoading: model.session.isSubmitting,
                isEnabled: canSubmit
            ) {
                submit()
            }
            .padding(.top, 6)
        }
        .animation(Motion.bouncy, value: mode)
        .animation(Motion.snappy, value: model.session.errorMessage)
    }

    private var footer: some View {
        Button {
            withAnimation(Motion.bouncy) {
                mode = mode == .login ? .signup : .login
                model.session.errorMessage = nil
            }
        } label: {
            Text(mode.toggle)
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(Theme.accent)
        }
        .buttonStyle(.pressable)
    }

    private func submit() {
        Task {
            switch mode {
            case .login:
                await model.session.login(email: email, password: password)
            case .signup:
                await model.session.signup(
                    email: email, password: password, displayName: displayName)
            }
        }
    }
}
