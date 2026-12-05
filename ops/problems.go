package ops

import "github.com/ZhijieGears/tagdata/gen"

// ogen v1.27.0 generates no constants for an x-extensible-enum.
const (
	ProblemEmpty                gen.ValueProblem = "empty"
	ProblemSyntax               gen.ValueProblem = "syntax"
	ProblemNotGS1               gen.ValueProblem = "not_gs1"
	ProblemUnsupportedSymbology gen.ValueProblem = "unsupported_symbology"
	ProblemUnknownAI            gen.ValueProblem = "unknown_ai"
	ProblemLength               gen.ValueProblem = "length"
	ProblemCharset              gen.ValueProblem = "charset"
	ProblemChecksum             gen.ValueProblem = "checksum"
	ProblemCompanyPrefix        gen.ValueProblem = "company_prefix"
	ProblemDate                 gen.ValueProblem = "date"
	ProblemTime                 gen.ValueProblem = "time"
	ProblemCode                 gen.ValueProblem = "code"
	ProblemRange                gen.ValueProblem = "range"
	ProblemFormat               gen.ValueProblem = "format"
	ProblemCoupon               gen.ValueProblem = "coupon"
	ProblemMissingAI            gen.ValueProblem = "missing_ai"
	ProblemExclusiveAI          gen.ValueProblem = "exclusive_ai"
	ProblemConflictingAI        gen.ValueProblem = "conflicting_ai"
	ProblemSerialRequired       gen.ValueProblem = "serial_required"
	ProblemNoPrimaryKey         gen.ValueProblem = "no_primary_key"
	ProblemKeyQualifiers        gen.ValueProblem = "key_qualifiers"
	ProblemDuplicateAI          gen.ValueProblem = "duplicate_ai"
	ProblemNotAttribute         gen.ValueProblem = "not_attribute"
	ProblemBelongsInPath        gen.ValueProblem = "belongs_in_path"
	ProblemNotUDI               gen.ValueProblem = "not_udi"
	ProblemMissingDI            gen.ValueProblem = "missing_di"
	ProblemMissingPI            gen.ValueProblem = "missing_pi"
	ProblemDuplicateIdentifier  gen.ValueProblem = "duplicate_identifier"
	ProblemNotEPC               gen.ValueProblem = "not_epc"
	ProblemHeader               gen.ValueProblem = "header"
	ProblemPartition            gen.ValueProblem = "partition"
	ProblemFilter               gen.ValueProblem = "filter"
	ProblemNotEncodable         gen.ValueProblem = "not_encodable"
	ProblemHostname             gen.ValueProblem = "hostname"
	ProblemFlags                gen.ValueProblem = "flags"
	ProblemChunk                gen.ValueProblem = "chunk"
	ProblemTNF                  gen.ValueProblem = "tnf"
	ProblemRecordType           gen.ValueProblem = "record_type"
	ProblemContainer            gen.ValueProblem = "container"
)

var Problems = []gen.ValueProblem{
	ProblemEmpty, ProblemSyntax, ProblemNotGS1, ProblemUnsupportedSymbology, ProblemUnknownAI, ProblemLength, ProblemCharset, ProblemChecksum, ProblemCompanyPrefix, ProblemDate, ProblemTime, ProblemCode, ProblemRange, ProblemFormat, ProblemCoupon, ProblemMissingAI, ProblemExclusiveAI, ProblemConflictingAI, ProblemSerialRequired, ProblemNoPrimaryKey, ProblemKeyQualifiers, ProblemDuplicateAI, ProblemNotAttribute, ProblemBelongsInPath, ProblemNotUDI, ProblemMissingDI, ProblemMissingPI, ProblemDuplicateIdentifier, ProblemNotEPC, ProblemHeader, ProblemPartition, ProblemFilter, ProblemNotEncodable, ProblemHostname, ProblemFlags, ProblemChunk, ProblemTNF, ProblemRecordType, ProblemContainer,
}
