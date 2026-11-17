import CryptoKit
import Foundation
import Security

struct PairingCode: Decodable {
    let address: URL
    let fingerprint: String
    let code: String
}

struct Device: Codable {
    let address: URL
    let fingerprint: String
    let token: String

    private static var key: [String: Any] {
        [kSecClass as String: kSecClassGenericPassword,
         kSecAttrService as String: "GuideLocal", kSecAttrAccount as String: "paired-pc"]
    }

    static func load() -> Self? {
        var query = key
        query[kSecReturnData as String] = true
        var result: CFTypeRef?
        guard SecItemCopyMatching(query as CFDictionary, &result) == errSecSuccess,
              let data = result as? Data else { return nil }
        return try? JSONDecoder().decode(Self.self, from: data)
    }

    func save() throws {
        let data = try JSONEncoder().encode(self)
        var item = Self.key
        item[kSecValueData as String] = data
        item[kSecAttrAccessible as String] = kSecAttrAccessibleWhenUnlockedThisDeviceOnly
        var status = SecItemAdd(item as CFDictionary, nil)
        if status == errSecDuplicateItem {
            status = SecItemUpdate(Self.key as CFDictionary, [kSecValueData as String: data] as CFDictionary)
        }
        guard status == errSecSuccess else { throw ConnectionError.storage }
    }

    static func remove() {
        SecItemDelete(key as CFDictionary)
    }
}

enum ConnectionError: LocalizedError {
    case invalidCode, rejected(Int), storage

    var errorDescription: String? {
        switch self {
        case .invalidCode: "El QR de GuideLocal no es válido."
        case .rejected(401): "La PC rechazó el acceso. Generá un QR nuevo y volvé a emparejar."
        case .rejected(let status): "La PC devolvió un error (\(status))."
        case .storage: "No se pudo guardar el emparejamiento."
        }
    }
}

final class PinnedConnection: NSObject, URLSessionTaskDelegate {
    private let address: URL
    private let fingerprint: String
    private lazy var session = URLSession(configuration: .ephemeral, delegate: self, delegateQueue: nil)

    init(address: URL, fingerprint: String) throws {
        guard address.scheme == "https", address.host != nil,
              address.user == nil, address.password == nil, address.query == nil,
              address.fragment == nil, address.path.isEmpty,
              fingerprint.utf8.count == 64,
              fingerprint.utf8.allSatisfy({ (48...57).contains($0) || (97...102).contains($0) })
        else { throw ConnectionError.invalidCode }
        self.address = address
        self.fingerprint = fingerprint
    }

    func close() { session.invalidateAndCancel() }

    func post<Result: Decodable>(_ path: String, body: some Encodable, token: String? = nil) async throws -> Result {
        try await request(path, method: "POST", body: JSONEncoder().encode(body), token: token)
    }

    func request<Result: Decodable>(_ path: String, method: String = "GET", body: Data? = nil,
                                    token: String?, assisted: Bool = false, observeOnly: Bool = false) async throws -> Result {
        var url = address.appendingPathComponent(path)
        if assisted { url.append(queryItems: [URLQueryItem(name: "assisted", value: "true")]) }
        if observeOnly { url.append(queryItems: [URLQueryItem(name: "observe_only", value: "true")]) }
        var request = URLRequest(url: url, timeoutInterval: 75)
        request.httpMethod = method
        request.httpBody = body
        if body != nil { request.setValue("application/json", forHTTPHeaderField: "Content-Type") }
        if let token { request.setValue("Bearer " + token, forHTTPHeaderField: "Authorization") }
        let (data, response) = try await session.data(for: request)
        let status = (response as? HTTPURLResponse)?.statusCode ?? 0
        guard (200..<300).contains(status) else { throw ConnectionError.rejected(status) }
        return try JSONDecoder().decode(Result.self, from: data)
    }

    func urlSession(_ session: URLSession, didReceive challenge: URLAuthenticationChallenge,
                    completionHandler: @escaping (URLSession.AuthChallengeDisposition, URLCredential?) -> Void) {
        guard challenge.protectionSpace.authenticationMethod == NSURLAuthenticationMethodServerTrust,
              challenge.protectionSpace.host == address.host,
              let trust = challenge.protectionSpace.serverTrust,
              let certificate = (SecTrustCopyCertificateChain(trust) as? [SecCertificate])?.first else {
            completionHandler(.cancelAuthenticationChallenge, nil)
            return
        }
        let digest = SHA256.hash(data: SecCertificateCopyData(certificate) as Data)
        let presented = digest.map { String(format: "%02x", $0) }.joined()
        guard presented == fingerprint else {
            completionHandler(.cancelAuthenticationChallenge, nil)
            return
        }
        completionHandler(.useCredential, URLCredential(trust: trust))
    }

    func urlSession(_ session: URLSession, task: URLSessionTask,
                    willPerformHTTPRedirection response: HTTPURLResponse, newRequest request: URLRequest,
                    completionHandler: @escaping (URLRequest?) -> Void) {
        completionHandler(nil)
    }
}
