import XCTest
import SwiftTreeSitter
import TreeSitterHare

final class TreeSitterHareTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_hare())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Hare grammar")
    }
}
