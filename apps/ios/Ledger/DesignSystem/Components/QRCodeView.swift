import CoreImage.CIFilterBuiltins
import SwiftUI

struct QRCodeView: View {
    let string: String

    private static let context = CIContext()

    private var image: Image? {
        let filter = CIFilter.qrCodeGenerator()
        filter.message = Data(string.utf8)
        filter.correctionLevel = "M"
        guard let output = filter.outputImage else { return nil }
        let scaled = output.transformed(by: CGAffineTransform(scaleX: 12, y: 12))
        guard let cgImage = Self.context.createCGImage(scaled, from: scaled.extent) else {
            return nil
        }
        return Image(decorative: cgImage, scale: 1, orientation: .up)
            .interpolation(.none)
    }

    var body: some View {
        Group {
            if let image {
                image.resizable().scaledToFit()
            } else {
                Image(systemName: "qrcode")
                    .resizable()
                    .scaledToFit()
                    .foregroundStyle(.black)
            }
        }
        .accessibilityHidden(true)
    }
}
