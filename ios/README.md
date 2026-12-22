# GuideLocal for iPhone

SwiftUI client targeting iOS 17 or later. Includes chat with or without a camera, dictation when iOS supports on-device recognition, Spanish voices, mute, and speech speed. Observation and visual tracking are experimental; see the [specification](../SPEC.md) and [status](../STATUS.md).

## Build

1. On a Mac, install Xcode, its iOS components, and XcodeGen. Complete Xcode's initial setup.
2. From `ios/`, run `xcodegen generate` and open `GuideLocal.xcodeproj`.
3. For a real device, configure your signing team and an available bundle identifier in Signing & Capabilities. Select the iPhone and run. Personal signing and pairing data are not included in this repository.

To verify a simulator build without signing:

```sh
xcodegen generate
xcodebuild -project GuideLocal.xcodeproj -scheme GuideLocal \
  -sdk iphonesimulator -configuration Debug \
  -derivedDataPath /tmp/guidelocal-build CODE_SIGNING_ALLOWED=NO build
```

The simulator is useful for builds and UI review. Camera, dictation, and tracking acceptance require a real device.

## Connect the LAN backend

Add the following to the `.env` read by the backend. Replace `PC_LAN_IP` with the server's actual address before starting:

```dotenv
GUIDELOCAL_MOBILE_LISTEN=PC_LAN_IP:8443
GUIDELOCAL_MOBILE_ORIGIN=https://PC_LAN_IP:8443
```

Keep `BACKEND_HOST=127.0.0.1`. Allow TCP 8443 through the firewall only for your trusted private subnet. Start Perception, Ollama, and the backend as described in the [README](../README.md).

In a browser on the server, open <http://127.0.0.1:8080/mobile/setup>, generate the temporary QR, and scan it in the app. The QR contains pairing material: never publish it or include it in reports. The backend retains its identity in the data directory; the app checks the TLS fingerprint and stores its credential in Keychain.

If the IP changes, update the origin and pair again. The backend must be running and reachable from the phone. The project does not automatically install Windows services or startup tasks.
