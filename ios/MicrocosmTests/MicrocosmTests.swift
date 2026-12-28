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

        // M2.4 Observation tests: map layout, agent observations, locations, paginated events, chronicle
        var mapErr: NSError?
        let mapJSON = sess.getMapLayoutJSON(&mapErr)
        XCTAssertNil(mapErr)
        XCTAssertTrue(mapJSON.contains("buildings"))

        var obsErr: NSError?
        let obsJSON = sess.getAgentsObservationJSON(&obsErr)
        XCTAssertNil(obsErr)
        XCTAssertTrue(obsJSON.contains("behavior_visual"))

        var locErr: NSError?
        let locJSON = sess.getLocationDetailsJSON(&locErr)
        XCTAssertNil(locErr)
        XCTAssertTrue(locJSON.contains("privacy"))

        var pevErr: NSError?
        let pevJSON = sess.getEventsPaginatedJSON(0, limit: 10, actorFilter: "", locationFilter: "", categoryFilter: "all", error: &pevErr)
        XCTAssertNil(pevErr)
        XCTAssertFalse(pevJSON.isEmpty)

        var chErr: NSError?
        let chJSON = sess.getDailyChronicleJSON(1, error: &chErr)
        XCTAssertNil(chErr)
        XCTAssertTrue(chJSON.contains("total_events"))

        // M2.5 Mind Inspector, Social Network, Dyadic, and Psychological Timeline tests
        var netErr: NSError?
        let netJSON = sess.getSocialNetworkJSON("familiarity", minThreshold: 0, error: &netErr)
        XCTAssertNil(netErr)
        XCTAssertTrue(netJSON.contains("nodes"))

        if let data = obsJSON.data(using: .utf8),
           let arr = try? JSONSerialization.jsonObject(with: data) as? [[String: Any]],
           let firstID = arr.first?["id"] as? String {
            var insErr: NSError?
            let insJSON = sess.getAgentInspectorJSON(firstID, error: &insErr)
            XCTAssertNil(insErr)
            XCTAssertTrue(insJSON.contains("motivation_modules"))

            var tlErr: NSError?
            let tlJSON = sess.getPsychologicalTimelineJSON(firstID, error: &tlErr)
            XCTAssertNil(tlErr)
            XCTAssertTrue(tlJSON.contains("needs"))

            if arr.count > 1, let secondID = arr[1]["id"] as? String {
                var dyErr: NSError?
                let dyJSON = sess.getDyadicComparisonJSON(firstID, agentB: secondID, error: &dyErr)
                XCTAssertNil(dyErr)
                XCTAssertTrue(dyJSON.contains("trust_asymmetry"))
            }
        }

        try sess.pauseWorld()
        try sess.resumeWorld()
        try sess.saveManualCheckpoint()
        try mgr!.closeWorld(byID: "mc_t1")

        var clErr: NSError?
        let cloned = mgr!.cloneWorld("mc_t1", newWorldID: "mc_t2", newName: "Cloned", error: &clErr)
        XCTAssertNil(clErr)
        XCTAssertTrue(cloned.contains("mc_t2"))

        try mgr!.deleteWorld("mc_t2")

        // M2.2 Template Studio tests: create blank -> validate -> trial run -> export/import -> delete
        var bErr: NSError?
        let blankJSON = mgr!.createBlankTemplateJSON("mc_blank", name: "Blank Studio", error: &bErr)
        XCTAssertNil(bErr)
        XCTAssertTrue(blankJSON.contains("mc_blank"))

        var vErr: NSError?
        let valJSON = mgr!.validateTemplateJSON(blankJSON, error: &vErr)
        XCTAssertNil(vErr)
        XCTAssertTrue(valJSON.contains("\"valid\":true"))

        var trErr: NSError?
        let trialJSON = mgr!.trialRunTemplateJSON(blankJSON, seed: 20261224, error: &trErr)
        XCTAssertNil(trErr)
        XCTAssertTrue(trialJSON.contains("\"initialized\":true") && trialJSON.contains("\"invariant_violations\":0"))

        var expErr: NSError?
        let yaml = mgr!.exportTemplateData("mc_blank", format: "yaml", error: &expErr)
        XCTAssertNil(expErr)
        XCTAssertFalse(yaml.isEmpty)
        try mgr!.deleteCustomTemplate("mc_blank")

        var impErr: NSError?
        let imported = mgr!.importTemplateData(yaml, format: "yaml", error: &impErr)
        XCTAssertNil(impErr)
        XCTAssertTrue(imported.contains("mc_blank"))

        // M2.3 Agent Studio tests: presets, schema, library, batch generation, YAML roundtrip
        var prErr: NSError?
        let presets = mgr!.listAgentPresetsJSON(&prErr)
        XCTAssertNil(prErr)
        XCTAssertTrue(presets.contains("empathetic"))

        var scErr: NSError?
        let schema = mgr!.getAgentSchemaJSON(&scErr)
        XCTAssertNil(scErr)
        XCTAssertTrue(schema.contains("psychsexual.wet"))

        var batchErr: NSError?
        let batch = mgr!.generateAgentBatchJSON(#"{"count":6,"min_age":22,"max_age":35,"preset_id":"balanced","diversity":0.2,"seed":20261224}"#, error: &batchErr)
        XCTAssertNil(batchErr)
        XCTAssertTrue(batch.contains("gen_"))

        var expAgErr: NSError?
        let agYAML = mgr!.exportAgentData("lin_chuan", format: "yaml", error: &expAgErr)
        XCTAssertNil(expAgErr)
        XCTAssertTrue(agYAML.contains("lin_chuan"))

        try mgr!.closeAll()
    }
}
