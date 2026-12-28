import XCTest
import SimulationCore
@testable import SimulationProbe

final class SimulationProbeTests: XCTestCase {
    func testGoBridgeInSimulator() throws {
        XCTAssertFalse(MobileEngineVersion().isEmpty)

        guard let configRoot = Bundle.main.resourcePath else {
            XCTFail("Missing Bundle.main.resourcePath")
            return
        }
        let tempDir = FileManager.default.temporaryDirectory
            .appendingPathComponent("SimProbeXCTest_\(UUID().uuidString)", isDirectory: true)
        try FileManager.default.createDirectory(at: tempDir, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: tempDir) }

        let session = MobileNewSession()
        XCTAssertNotNil(session)

        try session!.openWorld(configRoot, dataRoot: tempDir.path)
        try session!.stepSimulation(3600) // 1 hour
        var err1: NSError?
        let stateRaw = session!.getWorldStateJSON(&err1)
        XCTAssertNil(err1)
        XCTAssertTrue(stateRaw.contains("\"population\":12"), "Unexpected state: \(stateRaw)")

        try session!.saveCheckpoint()
        try session!.closeWorld()

        let session2 = MobileNewSession()!
        try session2.openWorld(configRoot, dataRoot: tempDir.path)
        var err2: NSError?
        let state2Raw = session2.getWorldStateJSON(&err2)
        XCTAssertNil(err2)
        XCTAssertTrue(state2Raw.contains("\"world_seconds\":3600") || state2Raw.contains("\"day\":1"), "Unexpected restored state: \(state2Raw)")
        try session2.closeWorld()
    }
}
