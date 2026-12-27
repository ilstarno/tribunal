// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

type frame string

const (
	findingRequestFrame  frame = "review-request"
	findingResponseFrame frame = "review-proposal"
	findingRecordFrame   frame = "review-record"
	sqlInputFrame        frame = "sql-input"
	sqlRequestFrame      frame = "sql-review-request"
	sqlResponseFrame     frame = "sql-review-proposal"
	sqlRecordFrame       frame = "sql-review-record"
	logicInputFrame      frame = "logic-input"
	logicRequestFrame    frame = "logic-review-request"
	logicProposalFrame   frame = "logic-review-proposal"
	logicRecordFrame     frame = "logic-review-record"
)
