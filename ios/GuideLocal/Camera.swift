import AVFoundation
import CoreImage
import UIKit
import SwiftUI

final class Camera: NSObject, AVCaptureMetadataOutputObjectsDelegate, AVCaptureVideoDataOutputSampleBufferDelegate {
    let session = AVCaptureSession()
    private let queue = DispatchQueue(label: "GuideLocal.camera")
    private let videoOutput = AVCaptureVideoDataOutput()
    private let imageContext = CIContext()
    private var latestFrame: CVPixelBuffer?
    private var onCode: ((String) -> Void)?

    func start(scanner: ((String) -> Void)? = nil) async throws {
        guard await AVCaptureDevice.requestAccess(for: .video) else { throw CameraError.permission }
        try await withCheckedThrowingContinuation { (continuation: CheckedContinuation<Void, Error>) in
            queue.async {
                if self.session.isRunning { self.session.stopRunning() }
                self.session.beginConfiguration()
                do {
                    self.session.inputs.forEach(self.session.removeInput)
                    self.session.outputs.forEach(self.session.removeOutput)
                    guard let camera = AVCaptureDevice.default(.builtInWideAngleCamera, for: .video, position: .back) else {
                        throw CameraError.unavailable
                    }
                    let input = try AVCaptureDeviceInput(device: camera)
                    guard self.session.canAddInput(input) else { throw CameraError.unavailable }
                    self.session.addInput(input)
                    self.latestFrame = nil
                    self.onCode = scanner
                    if scanner != nil {
                        let output = AVCaptureMetadataOutput()
                        guard self.session.canAddOutput(output) else { throw CameraError.unavailable }
                        self.session.addOutput(output)
                        output.setMetadataObjectsDelegate(self, queue: self.queue)
                        output.metadataObjectTypes = [.qr]
                    } else {
                        self.session.sessionPreset = .hd1280x720
                        guard self.session.canAddOutput(self.videoOutput) else { throw CameraError.unavailable }
                        self.session.addOutput(self.videoOutput)
                        self.videoOutput.alwaysDiscardsLateVideoFrames = true
                        self.videoOutput.setSampleBufferDelegate(self, queue: self.queue)
                        if let connection = self.videoOutput.connection(with: .video),
                           connection.isVideoRotationAngleSupported(90) {
                            connection.videoRotationAngle = 90
                        }
                    }
                    self.session.commitConfiguration()
                    self.session.startRunning()
                    continuation.resume()
                } catch {
                    self.session.commitConfiguration()
                    continuation.resume(throwing: error)
                }
            }
        }
    }

    func stop() {
        queue.async {
            self.onCode = nil
            self.latestFrame = nil
            if self.session.isRunning { self.session.stopRunning() }
        }
    }

    func capture() async throws -> Data {
        for _ in 0..<20 {
            try Task.checkCancellation()
            let frame: Data? = await withCheckedContinuation { continuation in
                queue.async {
                    guard self.session.isRunning, let buffer = self.latestFrame else {
                        continuation.resume(returning: nil)
                        return
                    }
                    let image = CIImage(cvPixelBuffer: buffer)
                    let jpeg = self.imageContext.createCGImage(image, from: image.extent)
                        .flatMap { UIImage(cgImage: $0).jpegData(compressionQuality: 0.82) }
                    continuation.resume(returning: jpeg)
                }
            }
            if let frame { return frame }
            try await Task.sleep(for: .milliseconds(50))
        }
        throw CameraError.unavailable
    }

    func captureOutput(_ output: AVCaptureOutput, didOutput sampleBuffer: CMSampleBuffer,
                       from connection: AVCaptureConnection) {
        latestFrame = CMSampleBufferGetImageBuffer(sampleBuffer)
    }

    func metadataOutput(_ output: AVCaptureMetadataOutput, didOutput metadataObjects: [AVMetadataObject], from connection: AVCaptureConnection) {
        guard let code = (metadataObjects.first as? AVMetadataMachineReadableCodeObject)?.stringValue,
              let callback = onCode else { return }
        onCode = nil
        DispatchQueue.main.async { callback(code) }
    }


}

enum CameraError: LocalizedError {
    case permission, unavailable

    var errorDescription: String? {
        switch self {
        case .permission: "Permití el acceso a la cámara en Ajustes."
        case .unavailable: "La cámara no pudo entregar una captura."
        }
    }
}

struct CameraPreview: UIViewRepresentable {
    let session: AVCaptureSession

    class PreviewView: UIView {
        override class var layerClass: AnyClass { AVCaptureVideoPreviewLayer.self }
    }

    func makeUIView(context: Context) -> PreviewView {
        let view = PreviewView()
        if let layer = view.layer as? AVCaptureVideoPreviewLayer {
            layer.session = session
            layer.videoGravity = .resizeAspectFill
            if let connection = layer.connection, connection.isVideoRotationAngleSupported(90) {
                connection.videoRotationAngle = 90
            }
        }
        return view
    }

    func updateUIView(_ uiView: PreviewView, context: Context) {}
}
