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

    func testM25AAgentPersistenceAndDynamicPopulation() throws {
        let tmp = FileManager.default.temporaryDirectory.appendingPathComponent("mc_m25a_\(UUID().uuidString)")
        try FileManager.default.createDirectory(at: tmp, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: tmp) }

        guard let configPath = Bundle.main.resourcePath else {
            XCTFail("Missing Bundle.main.resourcePath")
            return
        }
        var err: NSError?
        var mgr = MobileNewMicrocosmManager(configPath, tmp.path, &err)
        XCTAssertNil(err)
        XCTAssertNotNil(mgr)

        let p1 = ##"{"id":"swift_p1","name":"沈知微","gender":"Female","age":26,"occupation":"建筑师","schedule":{"wake_hour":6,"sleep_hour":22,"work_start":9,"work_end":18},"personality":{"openness":0.85,"conscientiousness":0.7,"extraversion":0.5,"agreeableness":0.7,"neuroticism":0.3,"empathy":0.88,"jealousy":0.2,"honesty":0.85,"ambition":0.6,"self_esteem":0.79,"curiosity":0.8,"independence":0.75},"likes":["阅读"],"dislikes":["喧闹"],"appearance":{"clothing_color":"#4A6B5D","hair_color":"#222222","hair_style":"long","height":1.66,"accessory":"","walk_speed":1.9},"psychsexual":{"preset":"Custom","ses":0.87},"bio":"Swift持久化测试"}"##
        let p2 = ##"{"id":"swift_p2","name":"顾言","gender":"Male","age":29,"occupation":"摄影师","schedule":{"wake_hour":7,"sleep_hour":23,"work_start":10,"work_end":18},"personality":{"openness":0.75,"conscientiousness":0.6,"extraversion":0.65,"agreeableness":0.6,"neuroticism":0.4,"empathy":0.65,"jealousy":0.3,"honesty":0.7,"ambition":0.65,"self_esteem":0.68,"curiosity":0.75,"independence":0.7},"likes":["摄影"],"dislikes":["熬夜"],"appearance":{"clothing_color":"#4A5A70","hair_color":"#1E1E1E","hair_style":"short","height":1.78,"accessory":"","walk_speed":1.85}}"##

        _ = mgr!.saveAgentProfileJSON(p1, error: &err)
        XCTAssertNil(err)
        _ = mgr!.saveAgentProfileJSON(p2, error: &err)
        XCTAssertNil(err)
        try mgr!.closeAll()

        // Reopen manager to verify restart persistence
        mgr = MobileNewMicrocosmManager(configPath, tmp.path, &err)
        XCTAssertNil(err)
        let libJSON = mgr!.listAgentLibraryJSON("沈知微", error: &err)
        XCTAssertNil(err)
        let decoded = try JSONDecoder().decode([CharacterTemplateItem].self, from: Data(libJSON.utf8))
        XCTAssertEqual(decoded.count, 1)
        XCTAssertEqual(decoded.first?.personality?.self_esteem ?? 0, 0.79, accuracy: 0.001)
        XCTAssertEqual(decoded.first?.psychsexual?.ses ?? 0, 0.87, accuracy: 0.001)
        XCTAssertEqual(decoded.first?.bio, "Swift持久化测试")

        // Create 12-person mixed world (2 custom + 10 random)
        let createReq = #"{"template_id":"village","world_id":"swift_w1","world_name":"Swift Mixed 12","population":12,"seed":20261224,"generation_mode":"hybrid","selected_profile_ids":["swift_p1","swift_p2"]}"#
        let created = mgr!.createWorldJSON(createReq, error: &err)
        XCTAssertNil(err)
        XCTAssertTrue(created.contains("swift_w1"))

        // Create smaller world for dynamic add/remove
        let createDyn = #"{"template_id":"village","world_id":"swift_dyn","world_name":"Swift Dyn","population":4,"seed":20261224,"generation_mode":"random"}"#
        _ = mgr!.createWorldJSON(createDyn, error: &err)
        XCTAssertNil(err)

        let afterAdd = mgr!.addAgent(toWorldJSON: "swift_dyn", requestJSON: #"{"profile_id":"swift_p1"}"#, error: &err)
        XCTAssertNil(err)
        XCTAssertTrue(afterAdd.contains("沈知微"))

        let afterRemove = mgr!.removeAgent(fromWorld: "swift_dyn", agentID: "swift_p1", error: &err)
        XCTAssertNil(err)
        XCTAssertFalse(afterRemove.contains("\"id\":\"swift_p1\""))

        try mgr!.closeAll()
    }
}
