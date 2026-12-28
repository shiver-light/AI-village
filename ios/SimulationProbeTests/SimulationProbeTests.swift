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
        let t0 = CFAbsoluteTimeGetCurrent()
        try session!.stepSimulation(86400) // 1 simulated day benchmark
        let elapsedMs = (CFAbsoluteTimeGetCurrent() - t0) * 1000.0
        var err1: NSError?
        let stateRaw = session!.getWorldStateJSON(&err1)
        XCTAssertNil(err1)
        var memErr: NSError?
        let memRaw = session!.getMemoryStatsJSON(&memErr)
        XCTAssertNil(memErr)
        print("PHYS_BENCH_1D elapsed_ms=\(String(format: "%.1f", elapsedMs)) rtf=\(String(format: "%.1f", 86400.0 / (elapsedMs / 1000.0)))x state=\(stateRaw) mem=\(memRaw)")
        XCTAssertTrue(stateRaw.contains("\"population\":12"), "Unexpected state: \(stateRaw)")

        // Test Scheduler SubmitJob + RunJob + CalculatePendingTime + GetRuntimeStatus on iOS
        var subErr: NSError?
        let jobID = session!.submitJob("Manual", targetSimSeconds: 3600, error: &subErr)
        XCTAssertNil(subErr)
        XCTAssertFalse(jobID.isEmpty)
        var runErr: NSError?
        let jobJSON = session!.runJob(jobID, batteryLevel: 0.9, lowPower: false, thermalState: "nominal", memoryPressure: "normal", error: &runErr)
        XCTAssertNil(runErr)
        XCTAssertTrue(jobJSON.contains("\"Completed\""), "Unexpected job JSON: \(jobJSON)")
        var stErr: NSError?
        let rtStatus = session!.getRuntimeStatus(&stErr)
        XCTAssertNil(stErr)
        XCTAssertTrue(rtStatus.contains("\"world_seconds\""), "Unexpected runtime status: \(rtStatus)")

        try session!.saveCheckpoint()
        try session!.closeWorld()

        let session2 = MobileNewSession()!
        try session2.openWorld(configRoot, dataRoot: tempDir.path)
        var err2: NSError?
        let state2Raw = session2.getWorldStateJSON(&err2)
        XCTAssertNil(err2)
        XCTAssertTrue(state2Raw.contains("\"world_seconds\":90000") || state2Raw.contains("\"day\":2"), "Unexpected restored state: \(state2Raw)")
        try session2.closeWorld()
    }
}
