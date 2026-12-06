import SwiftUI

struct NumericKeypad: View {
    @Binding var text: String
    var maxFractionDigits: Int = 8

    private let keys: [[String]] = [
        ["1", "2", "3"],
        ["4", "5", "6"],
        ["7", "8", "9"],
        [".", "0", "\u{232B}"],
    ]

    var body: some View {
        VStack(spacing: 10) {
            ForEach(keys, id: \.self) { row in
                HStack(spacing: 10) {
                    ForEach(row, id: \.self) { key in
                        KeypadKey(key: key) { press(key) }
                    }
                }
            }
        }
        .sensoryFeedback(.impact(weight: .light), trigger: text)
    }

    private func press(_ key: String) {
        switch key {
        case "\u{232B}":
            if !text.isEmpty { text.removeLast() }
        case ".":
            if !text.contains(".") { text += text.isEmpty ? "0." : "." }
        default:
            appendDigit(key)
        }
    }

    private func appendDigit(_ digit: String) {
        if text == "0" {
            text = digit
            return
        }
        if let dot = text.firstIndex(of: ".") {
            let fraction = text.distance(from: text.index(after: dot), to: text.endIndex)
            if fraction >= maxFractionDigits { return }
        }
        guard text.count < 12 else { return }
        text += digit
    }
}

private struct KeypadKey: View {
    let key: String
    let action: () -> Void

    private var isDelete: Bool { key == "\u{232B}" }

    var body: some View {
        Button(action: action) {
            Group {
                if isDelete {
                    Image(systemName: "delete.left.fill")
                } else {
                    Text(key)
                }
            }
            .font(.system(size: 28, weight: .medium, design: .rounded))
            .foregroundStyle(Theme.textPrimary)
            .frame(maxWidth: .infinity)
            .frame(height: 62)
            .contentShape(Rectangle())
        }
        .buttonStyle(.pressable(scale: 0.9))
        .accessibilityLabel(isDelete ? "Delete" : key)
    }
}
