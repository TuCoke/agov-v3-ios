import XCTest

final class AppTests: XCTestCase {
    private func screenshot(_ name: String) {
        let attachment = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        attachment.name = name
        attachment.lifetime = .keepAlways
        add(attachment)
    }

    func testStandaloneAcceptance() throws {
        let app = XCUIApplication(bundleIdentifier: "dev.gomaton.script")
        app.launchEnvironment["AGOV_LOCAL_PROBE"] = "1"
        app.launch()
        let acceptance = app.tabBars.buttons["sdk-acceptance-tab"]
        XCTAssertTrue(acceptance.waitForExistence(timeout: 25))
        acceptance.tap()
        let row = app.cells["probe-apkctl"]
        XCTAssertTrue(row.waitForExistence(timeout: 25))
        row.tap()
        let passed = row.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "PASS")).firstMatch
        XCTAssertTrue(passed.waitForExistence(timeout: 25), app.debugDescription)
        screenshot("standalone-apkctl-pass")
    }

    func testScriptRoundTrip() throws {
        continueAfterFailure = false
        let app = XCUIApplication(bundleIdentifier: "dev.gomaton.script")
        app.launch()
        defer { screenshot("04-final-state") }
        let run = app.buttons["运行脚本"]
        XCTAssertTrue(run.waitForExistence(timeout: 25), "Missing script launch button")
        screenshot("01-app-home")
        run.tap()
        let back = app.buttons["返回"]
        XCTAssertTrue(back.waitForExistence(timeout: 60), "Script did not reach UIKit after OCR loading and virtual display launch")
        XCTAssertTrue(app.staticTexts["v3 UIKit"].exists)
        screenshot("02-script-ui")
        back.tap()
        XCTAssertTrue(app.buttons["脚本已返回"].waitForExistence(timeout: 25), "Script callback did not return")
        screenshot("03-script-returned")
    }
}
