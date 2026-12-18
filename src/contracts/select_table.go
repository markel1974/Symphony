// Package contracts defines the neutral wire-format specifications shared
// between compiler plugins and sequencer plugins. A contract package must
// never import internal Symphony packages, so that neither the compiler nor
// the sequencer needs to know about the other to honor the same encoding.
package contracts

// Select table encoding layout. The table is a flat byte slice built by the
// compiler and parsed by the OpSelect executor. All offsets are relative to
// the start of the table.
const (
	// SelectTableHeaderLen is the size in bytes of the table header:
	// caseCount (uint32, little endian).
	SelectTableHeaderLen = 4

	// SelectTableCaseLen is the size in bytes of a single case entry.
	SelectTableCaseLen = 9

	// Field offsets within a case entry (relative to the case start).
	SelectCaseIsSendOffset    = 0
	SelectCaseIsDefaultOffset = 1
	SelectCaseLocalIdxOffset  = 2
	SelectCaseBodyIpOffset    = 5
)

// SelectTableLen returns the total byte length of a select table with the
// given number of cases.
func SelectTableLen(caseCount int) int {
	return SelectTableHeaderLen + caseCount*SelectTableCaseLen
}