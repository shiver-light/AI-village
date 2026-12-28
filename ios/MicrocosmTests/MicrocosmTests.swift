import XCTest
import SimulationCore
@testable import Microcosm

final class MicrocosmTests: XCTestCase {
    func testMicrocosmManagerEndToEnd() throws {
        guard let configRoot = Bundle.main.resourcePath else {
            XCTFail("Missing Bundle.main.resourcePath")
            return
        }
        let tempDir = FileManager.default.temporaryDirectory
            .appendingPathComponent("MicrocosmTests_\(UUID().uuidString)", isDirectory: true)
        try FileManager.default.createDirectory(at: tempDir, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: tempDir) }

        var err: NSError?
        let mgr = MobileNewMicrocosmManager(configRoot, tempDir.path, &err)
        XCTAssertNil(err)
        XCTAssertNotNil(mgr)

        var tplErr: NSError?
        let tpls = mgr!.listTemplatesJSON(&tplErr)
        XCTAssertNil(tplErr)
        XCTAssertTrue(tpls.contains("village") && tpls.contains("island") && tpls.contains("coliving") && tpls.contains("psych_lab"))

        var cErr: NSError?
        let created = mgr!.createWorldJSON(#"{"template_id":"coliving","world_id":"mc_t1","world_name":"Test Coliving","population":4,"seed":20261224}"#, error: &cErr)
        XCTAssertNil(cErr)
        XCTAssertTrue(created.contains("mc_t1"))

        let sess = try mgr!.openWorldSession("mc_t1")

        try sess.stepSimulation(1800)
        try sess.pauseWorld()
        try sess.resumeWorld()
        try sess.saveManualCheckpoint()
        try mgr!.closeWorld(byID: "mc_t1")

        var clErr: NSError?
        let cloned = mgr!.cloneWorld("mc_t1", newWorldID: "mc_t2", newName: "Cloned", error: &clErr)
        XCTAssertNil(clErr)
        XCTAssertTrue(cloned.contains("mc_t2"))

        try mgr!.deleteWorld("mc_t2")
        try mgr!.closeAll()
    }
}
