import AVFoundation
import Speech
import SwiftUI
import UIKit

@main
struct GuideLocalApp: App {
    var body: some Scene {
        WindowGroup { GuideView() }
    }
}

enum VoiceSpeed: String, CaseIterable, Identifiable {
    case slow = "Lenta"
    case normal = "Normal"
    case fast = "Rápida"
    case fastest = "Muy rápida"

    // Raw values are persisted preferences from the original Spanish UI.
    var id: Self { self }

    var displayName: String {
        switch self {
        case .slow: "Slow"
        case .normal: "Normal"
        case .fast: "Fast"
        case .fastest: "Very fast"
        }
    }

    var rate: Float {
        switch self {
        case .slow: 0.42
        case .normal: AVSpeechUtteranceDefaultSpeechRate
        case .fast: 0.58
        case .fastest: 0.65
        }
    }
}

struct ChatMessage: Decodable, Identifiable {
    let id: String
    let role: String
    let content: String
}

@MainActor
final class GuideModel: ObservableObject {
    @Published var device = Device.load()
    @Published var draft = ""
    @Published var error: String?
    @Published var messages: [ChatMessage] = []
    @Published var cameraOn = false
    @Published var markingReference = false
    @Published private(set) var hasReference = false
    @Published private(set) var referenceVisible: Bool?
    @Published private(set) var lastLearnedView: Date?
    private var objectReference: Data?
    @Published private(set) var muted = UserDefaults.standard.bool(forKey: "GuideLocal.muted")
    @Published var scanning = false
    @Published var busy = false
    @Published var listening = false

    @Published var voiceSpeed = VoiceSpeed(rawValue: UserDefaults.standard.string(forKey: "GuideLocal.voiceSpeed") ?? "") ?? .fast {
        didSet { UserDefaults.standard.set(voiceSpeed.rawValue, forKey: "GuideLocal.voiceSpeed") }
    }
    @Published var voiceID = UserDefaults.standard.string(forKey: "GuideLocal.voice") ?? "" {
        didSet { UserDefaults.standard.set(voiceID, forKey: "GuideLocal.voice") }
    }
    let spanishVoices = AVSpeechSynthesisVoice.speechVoices()
        .filter { $0.language.lowercased().hasPrefix("es-") }
        .sorted { ($0.language, $0.name, $0.identifier) < ($1.language, $1.name, $1.identifier) }

    let camera = Camera()
    private let voice = AVSpeechSynthesizer()
    private var audio: AVAudioEngine?
    private var recognition: SFSpeechRecognitionTask?
    private var audioRequest: SFSpeechAudioBufferRecognitionRequest?
    private var dictationID: UUID?
    private var mediaGeneration = UUID()
    private var connection: PinnedConnection?
    private var sessionID: String?
    private var creatingSession: Task<String, Error>?
    private var observation: Task<Void, Never>?
    private var visualGoalSet = false
    private var openingCamera = false

    private struct Snapshot: Decodable {
        struct Info: Decodable { let id: String }
        let session: Info
        let messages: [ChatMessage]?
    }

    private struct TimedFrame {
        let jpeg: Data
        let date: Date
    }

    private struct FrameWindow: Encodable {
        let image_base64: String
        let capture_timestamp: String
        let earlier_frames: [String]
        let reference_base64: String?
    }

    private struct AcceptedFrame: Decodable {
        let frame_id: String
        let reference_visible: Bool?
        let learned_new_view: Bool?
    }

    private func session(using link: PinnedConnection, device: Device) async throws -> String {
        if let sessionID { return sessionID }
        if let creatingSession { return try await creatingSession.value }
        let creation = Task {
            let created: Snapshot = try await link.post("api/sessions", body: [
                "goal": "Asistencia visual en vivo", "mode": "on_demand"
            ], token: device.token)
            try Task.checkCancellation()
            sessionID = created.session.id
            return created.session.id
        }
        creatingSession = creation
        defer {
            if !creation.isCancelled { creatingSession = nil }
        }
        return try await creation.value
    }

    private func startObservation() {
        guard observation == nil, cameraOn, !busy, let device else { return }
        let generation = mediaGeneration
        observation = Task {
            defer {
                if mediaGeneration == generation { observation = nil }
            }
            do {
                let link = try connection ?? PinnedConnection(address: device.address, fingerprint: device.fingerprint)
                connection = link
                let id = try await session(using: link, device: device)
                let mode = try JSONEncoder().encode(["mode": "assisted"])
                let _: Snapshot = try await link.request("api/sessions/\(id)", method: "PATCH", body: mode, token: device.token)
                var recent: [TimedFrame] = []
                let capture = Task {
                    while !Task.isCancelled && generation == mediaGeneration {
                        let start = ContinuousClock.now
                        if let jpeg = try? await camera.capture(), !Task.isCancelled, generation == mediaGeneration {
                            recent.append(TimedFrame(jpeg: jpeg, date: Date()))
                            if recent.count > 12 { recent.removeFirst() }
                        }
                        try await Task.sleep(until: start.advanced(by: .milliseconds(500)), clock: .continuous)
                    }
                }
                defer { capture.cancel() }
                var lastSent: Date?
                while !Task.isCancelled && generation == mediaGeneration {
                    let started = ContinuousClock.now
                    guard recent.count >= 4, let newest = recent.last, newest.date != lastSent else {
                        try await Task.sleep(for: .milliseconds(250))
                        continue
                    }
                    let window = Array(recent.suffix(8))
                    let samples = (0..<3).map { window[$0 * (window.count - 1) / 3] }
                    let reference = objectReference
                    let body = try JSONEncoder().encode(FrameWindow(
                        image_base64: newest.jpeg.base64EncodedString(),
                        capture_timestamp: ISO8601DateFormatter().string(from: newest.date),
                        earlier_frames: samples.map { $0.jpeg.base64EncodedString() },
                        reference_base64: reference?.base64EncodedString()
                    ))
                    lastSent = newest.date
                    let accepted: AcceptedFrame = try await link.request("api/sessions/\(id)/frames", method: "POST",
                                                                  body: body, token: device.token, assisted: true, observeOnly: busy)
                    if !Task.isCancelled, generation == mediaGeneration, reference == objectReference {
                        referenceVisible = accepted.reference_visible
                        if accepted.learned_new_view == true { lastLearnedView = Date() }
                    }
                    let snapshot: Snapshot = try await link.request("api/sessions/\(id)", token: device.token)
                    guard !Task.isCancelled, generation == mediaGeneration else { break }
                    let known = Set(messages.map(\.id))
                    let incoming = (snapshot.messages ?? []).filter { $0.role == "assistant" && !known.contains($0.id) }
                    if !busy { messages.append(contentsOf: incoming) }
                    if !busy, !listening, let latest = incoming.last { speak(latest.content) }
                    try await Task.sleep(until: started.advanced(by: .seconds(1)), clock: .continuous)
                }
            } catch {
                if !Task.isCancelled && generation == mediaGeneration {
                    self.error = error.localizedDescription
                    camera.stop()
                    cameraOn = false
                    referenceVisible = nil
                    lastLearnedView = nil
                }
            }
        }
    }

    private func stopObservation() -> Task<Void, Never>? {
        let task = observation
        observation = nil
        task?.cancel()
        return task
    }

    func scan() async {
        guard !scanning, !busy else { return }
        error = nil
        scanning = true
        do {
            try await camera.start { [weak self] code in
                guard let self, self.scanning else { return }
                Task { await self.pair(code) }
            }
        } catch {
            scanning = false
            self.error = error.localizedDescription
        }
    }

    private func pair(_ rawCode: String) async {
        scanning = false
        camera.stop()
        busy = true
        defer { busy = false }
        do {
            guard let code = try? JSONDecoder().decode(PairingCode.self, from: Data(rawCode.utf8)) else {
                throw ConnectionError.invalidCode
            }
            let link = try PinnedConnection(address: code.address, fingerprint: code.fingerprint)
            defer { link.close() }
            struct Reply: Decodable { let token: String }
            let reply: Reply = try await link.post("mobile/pair", body: ["code": code.code])
            let paired = Device(address: code.address, fingerprint: code.fingerprint, token: reply.token)
            try paired.save()
            device = paired
        } catch { self.error = error.localizedDescription }
    }

    func toggleCamera() async {
        if cameraOn {
            mediaGeneration = UUID()
            _ = stopObservation()
            camera.stop()
            cameraOn = false
            referenceVisible = nil
            lastLearnedView = nil
            markingReference = false
            return
        }
        guard !openingCamera else { return }
        openingCamera = true
        defer { openingCamera = false }
        do {
            try await openCamera()
            startObservation()
        }
        catch { self.error = error.localizedDescription }
    }

    func markObject() async {
        guard cameraOn, !busy else { return }
        if !markingReference {
            markingReference = true
            return
        }
        busy = true
        let generation = mediaGeneration
        defer {
            busy = false
            startObservation()
        }
        let previous = stopObservation()
        await previous?.value
        do {
            let data = try await camera.capture()
            guard cameraOn, generation == mediaGeneration else { return }
            guard let image = UIImage(data: data)?.cgImage else { throw CameraError.unavailable }
            let side = min(image.width, image.height) / 3
            let region = CGRect(x: (image.width - side) / 2, y: (image.height - side) / 2, width: side, height: side)
            guard let crop = image.cropping(to: region),
                  let jpeg = UIImage(cgImage: crop).jpegData(compressionQuality: 0.75) else {
                throw CameraError.unavailable
            }
            referenceVisible = nil
            lastLearnedView = nil
            objectReference = jpeg
            hasReference = true
            markingReference = false
            error = nil
        } catch {
            self.error = error.localizedDescription
        }
    }

    func clearReference() {
        referenceVisible = nil
        lastLearnedView = nil
        objectReference = nil
        hasReference = false
        markingReference = false
    }

    private func openCamera() async throws {
        let generation = mediaGeneration
        try await camera.start()
        guard generation == mediaGeneration else {
            camera.stop()
            throw CancellationError()
        }
        cameraOn = true
    }

    func send() async {
        let question = draft.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !busy, !openingCamera, !listening, !question.isEmpty, let device else { return }
        busy = true
        error = nil
        draft = ""
        let message = ChatMessage(id: UUID().uuidString, role: "user", content: question)
        messages.append(message)
        defer {
            busy = false
            startObservation()
        }

        do {
            let generation = mediaGeneration
            let useCamera = cameraOn
            struct Question: Encodable {
                let question: String
                let text_only: Bool
                let image_base64: String?
                let capture_timestamp: String?
            }
            var image: String?
            var capturedAt: String?
            if useCamera {
                let photo = try await camera.capture()
                guard generation == mediaGeneration else { throw CancellationError() }
                image = try resizedJPEG(photo).base64EncodedString()
                capturedAt = ISO8601DateFormatter().string(from: Date())
            }
            let request = Question(question: question, text_only: !useCamera,
                                   image_base64: image, capture_timestamp: capturedAt)
            let link = try connection ?? PinnedConnection(address: device.address, fingerprint: device.fingerprint)
            connection = link
            let id = try await session(using: link, device: device)
            guard generation == mediaGeneration else { throw CancellationError() }
            let normalized = question.folding(options: [.diacriticInsensitive, .caseInsensitive], locale: .current)
            if useCamera && (!visualGoalSet || ["ayudame", "guiame", "avisame"].contains(where: { normalized.contains($0) })) {
                let goal = try JSONEncoder().encode(["goal": question, "mode": "assisted"])
                let _: Snapshot = try await link.request("api/sessions/\(id)", method: "PATCH", body: goal, token: device.token)
                visualGoalSet = true
            }
            guard generation == mediaGeneration else { throw CancellationError() }
            struct Reply: Decodable { let assistant_message: ChatMessage }
            let retryUntil = ContinuousClock.now.advanced(by: .seconds(65))
            while true {
                guard generation == mediaGeneration else { throw CancellationError() }
                do {
                    let reply: Reply = try await link.post("api/sessions/\(id)/ask", body: request, token: device.token)
                    if !messages.contains(where: { $0.id == reply.assistant_message.id }) {
                        messages.append(reply.assistant_message)
                        if mediaGeneration == generation, !listening { speak(reply.assistant_message.content) }
                    }
                    break
                } catch ConnectionError.rejected(409) where ContinuousClock.now < retryUntil {
                    try await Task.sleep(for: .milliseconds(250))
                }
            }
        } catch {
            messages.removeAll { $0.id == message.id }
            draft = [question, draft].filter { !$0.isEmpty }.joined(separator: " ")
            if !(error is CancellationError) { self.error = error.localizedDescription }
        }
    }

    private func resizedJPEG(_ data: Data) throws -> Data {
        guard let image = UIImage(data: data) else { throw CameraError.unavailable }
        let scale = min(1, 1280 / max(image.size.width, image.size.height))
        let size = CGSize(width: image.size.width * scale, height: image.size.height * scale)
        let format = UIGraphicsImageRendererFormat()
        format.scale = 1
        return UIGraphicsImageRenderer(size: size, format: format).jpegData(withCompressionQuality: 0.82) { _ in
            image.draw(in: CGRect(origin: .zero, size: size))
        }
    }

    func dictate() async {
        if listening {
            finishDictation()
            return
        }
        guard dictationID == nil else { return }
        error = nil
        let id = UUID()
        dictationID = id
        let permission = await withCheckedContinuation { continuation in
            SFSpeechRecognizer.requestAuthorization { continuation.resume(returning: $0) }
        }
        guard dictationID == id else { return }
        guard permission == .authorized, await AVAudioApplication.requestRecordPermission() else {
            dictationID = nil
            error = "Allow microphone access and speech recognition in Settings."
            return
        }
        guard dictationID == id else { return }
        let recognizer = SFSpeechRecognizer(locale: Locale(identifier: "es-AR"))
        guard let recognizer, recognizer.isAvailable, recognizer.supportsOnDeviceRecognition else {
            dictationID = nil
            error = "On-device Spanish dictation is unavailable on this iPhone."
            return
        }

        voice.stopSpeaking(at: .immediate)
        let engine = AVAudioEngine()
        let request = SFSpeechAudioBufferRecognitionRequest()
        request.requiresOnDeviceRecognition = true
        request.shouldReportPartialResults = true
        let original = draft
        do {
            try AVAudioSession.sharedInstance().setCategory(.record, mode: .measurement)
            try AVAudioSession.sharedInstance().setActive(true)
            let input = engine.inputNode
            let format = input.outputFormat(forBus: 0)
            guard format.sampleRate > 0, format.channelCount > 0 else { throw CameraError.unavailable }
            input.installTap(onBus: 0, bufferSize: 1024, format: format) { buffer, _ in request.append(buffer) }
            audio = engine
            audioRequest = request
            try engine.start()
            listening = true
            recognition = recognizer.recognitionTask(with: request) { [weak self] result, failure in
                Task { @MainActor in
                    guard let self, self.dictationID == id else { return }
                    if let result {
                        self.draft = [original, result.bestTranscription.formattedString]
                            .filter { !$0.isEmpty }.joined(separator: " ")
                    }
                    if result?.isFinal == true || failure != nil {
                        if failure != nil && result == nil && self.draft == original {
                            self.error = "Transcription failed. Try again."
                        }
                        self.stopDictation()
                    }
                }
            }
        } catch {
            stopDictation()
            self.error = error.localizedDescription
        }
    }

    private func finishDictation() {
        if let audio {
            audio.stop()
            audio.inputNode.removeTap(onBus: 0)
            self.audio = nil
        }
        audioRequest?.endAudio()
        recognition?.finish()
    }

    private func stopDictation() {
        let hadAudio = audioRequest != nil || audio != nil
        dictationID = nil
        finishDictation()
        recognition?.cancel()
        recognition = nil
        audioRequest = nil
        listening = false
        if hadAudio { try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation) }
    }

    func toggleMute() {
        muted.toggle()
        UserDefaults.standard.set(muted, forKey: "GuideLocal.muted")
        if muted { voice.stopSpeaking(at: .immediate) }
    }

    // Spanish pronunciation sample for the existing Spanish speech feature.
    func previewVoice() {
        speak("Estoy cebando un mate.", preview: true)
    }

    private func speak(_ text: String, preview: Bool = false) {
        guard preview || !muted else { return }
        let chosen = spanishVoices.first { $0.identifier == voiceID }
            ?? spanishVoices.filter { $0.language == "es-AR" }.max { $0.quality.rawValue < $1.quality.rawValue }
            ?? spanishVoices.filter { $0.language != "es-ES" }.max { $0.quality.rawValue < $1.quality.rawValue }
            ?? spanishVoices.max { $0.quality.rawValue < $1.quality.rawValue }
        guard let chosen else {
            error = "No Spanish voice is available on this iPhone."
            return
        }
        voice.stopSpeaking(at: .immediate)
        try? AVAudioSession.sharedInstance().setCategory(.playback, mode: .spokenAudio)
        try? AVAudioSession.sharedInstance().setActive(true)
        let utterance = AVSpeechUtterance(string: text)
        utterance.voice = chosen
        utterance.rate = voiceSpeed.rate
        voice.speak(utterance)
    }

    func suspendMedia() {
        mediaGeneration = UUID()
        _ = stopObservation()
        camera.stop()
        cameraOn = false
        referenceVisible = nil
        lastLearnedView = nil
        markingReference = false
        scanning = false
        stopDictation()
        voice.stopSpeaking(at: .immediate)
    }

    func disconnect() {
        suspendMedia()
        connection?.close()
        connection = nil
        creatingSession?.cancel()
        creatingSession = nil
        sessionID = nil
        visualGoalSet = false
        clearReference()
        Device.remove()
        device = nil
        messages = []
        draft = ""
        error = nil
    }
}

@MainActor
struct GuideView: View {
    @StateObject private var model = GuideModel()
    @State private var voiceSettings = false
    @Environment(\.scenePhase) private var phase

    var body: some View {
        NavigationStack {
            VStack {
                if model.scanning || model.cameraOn {
                    GeometryReader { geometry in
                        let width = min(geometry.size.width, geometry.size.height * 9 / 16)
                        CameraPreview(session: model.camera.session)
                            .frame(width: width, height: width * 16 / 9)
                            .overlay {
                                if model.markingReference {
                                    Rectangle().stroke(.yellow, lineWidth: 2)
                                        .frame(width: width / 3, height: width / 3)
                                        .allowsHitTesting(false)
                                }
                            }
                            .clipShape(.rect(cornerRadius: 12))
                            .frame(maxWidth: .infinity, maxHeight: .infinity)
                    }
                    .layoutPriority(1)
                }
                if model.cameraOn {
                    if model.hasReference && !model.markingReference {
                        let visible = model.referenceVisible
                        Label(visible == true ? "Object detected" : visible == false ? "Object out of view" : "Searching for object",
                              systemImage: "circle.fill")
                            .foregroundStyle(visible == true ? Color.green : visible == false ? Color.yellow : Color.secondary)
                            .font(.footnote)
                        if visible == true, let learnedAt = model.lastLearnedView {
                            TimelineView(.explicit([learnedAt, learnedAt.addingTimeInterval(2)])) { timeline in
                                if timeline.date < learnedAt.addingTimeInterval(2) {
                                    Label("Learning…", systemImage: "circle.fill")
                                        .foregroundStyle(.blue)
                                        .font(.footnote)
                                }
                            }
                            .id(learnedAt)
                        }
                    }
                    if model.markingReference {
                        Text("Move the object closer until it fills the box.")
                            .font(.footnote)
                    }
                    HStack {
                        Button(model.markingReference ? "Save reference" : "Mark object") {
                            Task { await model.markObject() }
                        }
                        .disabled(model.busy)
                        if model.hasReference || model.markingReference {
                            Button(model.markingReference ? "Cancel" : "Remove reference") {
                                if model.markingReference { model.markingReference = false }
                                else { model.clearReference() }
                            }
                            .disabled(model.busy)
                        }
                    }
                    .font(.footnote)
                }
                if model.device == nil {
                    Text("Open Pair iPhone on the PC and scan the QR code.")
                    Button(model.scanning ? "Cancel" : "Scan QR") {
                        if model.scanning { model.suspendMedia() }
                        else { Task { await model.scan() } }
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(model.busy)
                } else {
                    ScrollView {
                        LazyVStack(spacing: 12) {
                            ForEach(model.messages) { message in
                                Text(message.content)
                                    .padding(10)
                                    .background(.thinMaterial, in: .rect(cornerRadius: 12))
                                    .frame(maxWidth: .infinity, alignment: message.role == "user" ? .trailing : .leading)
                            }
                            if model.busy { ProgressView("Thinking…") }
                        }
                        .scrollTargetLayout()
                    }
                    .defaultScrollAnchor(.bottom)
                    .frame(
                        minHeight: model.cameraOn && (!model.messages.isEmpty || model.busy) ? 100 : 0,
                        maxHeight: model.cameraOn ? (model.messages.isEmpty && !model.busy ? 0 : 100) : .infinity
                    )
                    HStack {
                        Button(model.listening ? "Stop" : "Dictate", systemImage: "mic") {
                            Task { await model.dictate() }
                        }.labelStyle(.iconOnly)
                        .accessibilityLabel(model.listening ? "Stop dictation" : "Dictate")
                        .disabled(model.busy)
                        TextField("Type or dictate", text: $model.draft, axis: .vertical)
                            .textFieldStyle(.roundedBorder)
                            .disabled(model.listening)
                        Button("Send", systemImage: "arrow.up.circle.fill") {
                            Task { await model.send() }
                        }.labelStyle(.iconOnly)
                        .disabled(model.busy || model.listening || model.draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                    }
                }
                if let error = model.error {
                    Text(error).font(.footnote).foregroundStyle(.red)
                }
            }
            .padding()
            .navigationTitle("GuideLocal")
            .toolbar {
                if model.device != nil {
                    Button(model.cameraOn ? "Stop observation" : "Watch with camera",
                           systemImage: model.cameraOn ? "video.slash" : "video") {
                        Task { await model.toggleCamera() }
                    }.labelStyle(.iconOnly)
                    .disabled(model.busy && !model.cameraOn)
                    Button(model.muted ? "Enable speech" : "Mute speech",
                           systemImage: model.muted ? "speaker.slash" : "speaker.wave.2") {
                        model.toggleMute()
                    }.labelStyle(.iconOnly)
                    Button("Choose voice", systemImage: "waveform") { voiceSettings = true }
                        .labelStyle(.iconOnly)
                        .disabled(model.listening)
                    Button("Unpair", systemImage: "link.badge.minus") { model.disconnect() }
                        .labelStyle(.iconOnly)
                        .disabled(model.busy)
                }
            }
            .sheet(isPresented: $voiceSettings) {
                NavigationStack {
                    Form {
                        Picker("Voice", selection: $model.voiceID) {
                            Text("Automatic Spanish voice").tag("")
                            ForEach(model.spanishVoices, id: \.identifier) { voice in
                                Text("\(voice.name) · \(voice.language)").tag(voice.identifier)
                            }
                        }
                        Picker("Speed", selection: $model.voiceSpeed) {
                            ForEach(VoiceSpeed.allCases) { speed in
                                Text(speed.displayName).tag(speed)
                            }
                        }
                        Button("Test voice") { model.previewVoice() }
                            .disabled(model.spanishVoices.isEmpty)
                        if model.spanishVoices.isEmpty {
                            Text("No Spanish voices found.")
                        }
                    }
                    .navigationTitle("GuideLocal voice")
                    .toolbar {
                        Button("Done") { voiceSettings = false }
                    }
                }
            }
            .onChange(of: phase) { _, value in
                if value == .background { model.suspendMedia() }
            }
        }
    }
}
