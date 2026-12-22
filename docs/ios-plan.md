# Original iPhone implementation plan — archived

> Historical plan. Current behavior and handoff are in [SPEC](../SPEC.md) and [STATUS](../STATUS.md).

The functional reference was [the original iPhone specification](ios-spec.md). Planned stages:

## 1. Contracts and environment

Inventory session, question, frame, and event APIs with reusable fixtures. Verify Xcode, iOS version, signing, and physical installation. Measure the existing server path and keep the deployment usable during development.

Exit criterion: installed iPhone build connected to the test backend.

## 2. Pairing and reconnection

Add persistent server identity, temporary QR codes, and revocable credentials. Protect REST and event access, validate the server on iOS, and store credentials securely. Test expiry, reuse, and a different server. Add local discovery and validate IP changes separately.

Exit criterion: pair once and reconnect over the LAN without manual IP/certificate configuration. Discovery remains pending in the current implementation.

## 3. Visual requests and speech

Implement chat drafts, permissions, rear-camera capture, and one image per question. Add editable Spanish dictation and fast interruptible speech. Verify permissions, headphones, speakers, and stopping playback before dictation. Test the complete PC/iPhone path before continuous capture.

Exit criterion: dictate, send a capture, and hear the answer with the Mac off.

## 4. Continuous observation

Integrate events, pause/resume, capture limits, and direct-query priority. Measure uploaded frames, detected changes, model requests, and published notices independently. Test sustained motion, brief gestures, and static scenes.

Determine which objects must be visible for the current step. Use reliable visibility evidence, wait when it is missing, and reevaluate after reacquisition. Moving a kettle while the mate cup is off-screen must not imply pouring progress. Tune frame windows and Perception using observed missed actions. Publish a correction once when it adds information.

Exit criterion: reproducible real-task detection, latency, and repetition results.

## 5. Deployment and recovery

Cross-compile for Windows, deploy over authorized SSH, and keep a rollback binary. Check startup, internal services, HTTPS, and recovery from sleep. Sign/install iOS and record physical test results, latency, errors, and permissions before expanding scope.

Exit criterion: installed app, working backend, and documented acceptance results.
