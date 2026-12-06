import LedgerKit
import SwiftUI

struct AssetAvatar: View {
    let symbol: String
    var size: CGFloat = 44

    private var gradient: LinearGradient {
        let hue = Double(stableHash(symbol) % 360) / 360
        let base = Color(hue: hue, saturation: 0.62, brightness: 0.95)
        let second = Color(
            hue: (hue + 0.08).truncatingRemainder(dividingBy: 1), saturation: 0.7, brightness: 0.75)
        return LinearGradient(
            colors: [base, second], startPoint: .topLeading, endPoint: .bottomTrailing)
    }

    var body: some View {
        Circle()
            .fill(gradient)
            .overlay {
                Circle().strokeBorder(.white.opacity(0.18), lineWidth: 1)
            }
            .overlay {
                Text(symbol.uppercased())
                    .font(.system(size: size * 0.34, weight: .bold, design: .rounded))
                    .foregroundStyle(.white)
                    .lineLimit(1)
                    .minimumScaleFactor(0.5)
                    .padding(.horizontal, size * 0.12)
            }
            .frame(width: size, height: size)
            .shadow(color: .black.opacity(0.3), radius: 6, y: 3)
    }
}
