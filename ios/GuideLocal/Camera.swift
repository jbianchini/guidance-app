import AVFoundation
import SwiftUI

final class Camera: NSObject, AVCaptureMetadataOutputObjectsDelegate, AVCapturePhotoCaptureDelegate {
    let session = AVCaptureSession()
    private let queue = DispatchQueue(label: "GuideLocal.camera")
    private let photoOutput = AVCapturePhotoOutput()
    private var pending: CheckedContinuation<Data, Error>?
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
                    self.onCode = scanner
                    if scanner != nil {
                        let output = AVCaptureMetadataOutput()
                        guard self.session.canAddOutput(output) else { throw CameraError.unavailable }
                        self.session.addOutput(output)
                        output.setMetadataObjectsDelegate(self, queue: self.queue)
                        output.metadataObjectTypes = [.qr]
                    } else {
                        self.session.sessionPreset = .photo
                        guard self.session.canAddOutput(self.photoOutput) else { throw CameraError.unavailable }
                        self.session.addOutput(self.photoOutput)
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
            if self.session.isRunning { self.session.stopRunning() }
        }
    }

    func capture() async throws -> Data {
        try await withCheckedThrowingContinuation { continuation in
            queue.async {
                guard self.pending == nil, self.session.isRunning, self.session.outputs.contains(self.photoOutput) else {
                    continuation.resume(throwing: CameraError.unavailable)
                    return
                }
                self.pending = continuation
                if let connection = self.photoOutput.connection(with: .video),
                   connection.isVideoRotationAngleSupported(90) {
                    connection.videoRotationAngle = 90
                }
                self.photoOutput.capturePhoto(with: AVCapturePhotoSettings(), delegate: self)
            }
        }
    }

    func metadataOutput(_ output: AVCaptureMetadataOutput, didOutput metadataObjects: [AVMetadataObject], from connection: AVCaptureConnection) {
        guard let code = (metadataObjects.first as? AVMetadataMachineReadableCodeObject)?.stringValue,
              let callback = onCode else { return }
        onCode = nil
        DispatchQueue.main.async { callback(code) }
    }

    func photoOutput(_ output: AVCapturePhotoOutput, didFinishProcessingPhoto photo: AVCapturePhoto, error: Error?) {
        let result = photo.fileDataRepresentation()
        queue.async {
            let pending = self.pending
            self.pending = nil
            if let error { pending?.resume(throwing: error) }
            else if let result { pending?.resume(returning: result) }
            else { pending?.resume(throwing: CameraError.unavailable) }
        }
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
        }
        return view
    }

    func updateUIView(_ uiView: PreviewView, context: Context) {}
}
