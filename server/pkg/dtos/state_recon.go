package dtos

// StateRecon holds the state reconciliation (recon) returns filed with a Form 1099-NEC or
// 1099-MISC submission, keyed by state. Recon is the annual summary that ties the state income
// tax withheld and remitted over the year to the withholding on the returns filed with the state;
// Alabama, Pennsylvania, Vermont and West Virginia require it when state filing is enabled.
//
// The API reads StateReconData only at the top level of a create, update or validateform request
// and returns it once per submission in Form1099Records[].StateReconData.
type StateRecon struct {
	AL *ALStateRecon `json:"AL,omitempty"`
	PA *PAStateRecon `json:"PA,omitempty"`
	VT *VTStateRecon `json:"VT,omitempty"`
	WV *WVStateRecon `json:"WV,omitempty"`
}

// Alabama

// ALStateRecon holds Alabama's recon return.
type ALStateRecon struct {
	FormA3 *ALFormA3 `json:"FormA3,omitempty"`
}

// ALFormA3 is Alabama Form A-3, the annual reconciliation of Alabama income tax withheld.
type ALFormA3 struct {
	// AccountNumber is the Alabama withholding ID number, such as "0000123456" or "R007999999".
	AccountNumber *string `json:"AccountNumber,omitempty"`
	// NumberOf1099W2 is the total number of W-2 and 1099 forms.
	NumberOf1099W2             *int              `json:"NumberOf1099W2,omitempty"`
	IncomeTaxWithheldAndRemitt []ALMonthlyTax    `json:"IncomeTaxWithheldAndRemitt,omitempty"`
	PaymentDetails             *ALPaymentDetails `json:"PaymentDetails,omitempty"`
	// EFTDebitInfo is the payment source when PaymentDetails.PaymentMethod is ALPaymentMethodEFTDebit.
	EFTDebitInfo *ALEFTDebitInfo `json:"EFTDebitInfo,omitempty"`
	// FundingSource is the payer address used to identify an International ACH Transaction.
	FundingSource *ALFundingSource `json:"FundingSource,omitempty"`
}

// ALMonthlyTax holds the Alabama tax withheld and remitted for one month.
type ALMonthlyTax struct {
	Month       *ALMonth `json:"Month,omitempty"`
	TaxWithheld *float64 `json:"TaxWithheld,omitempty"`
	TaxPaid     *float64 `json:"TaxPaid,omitempty"`
}

// ALPaymentDetails holds the Form A-3 totals and how a balance due is paid.
type ALPaymentDetails struct {
	TotalTaxRemitt         *float64 `json:"TotalTaxRemitt,omitempty"`
	TotalTaxWithheld1099W2 *float64 `json:"TotalTaxWithheld1099W2,omitempty"`
	// TotalTaxDue applies when the total withheld exceeds the total remitted.
	TotalTaxDue *float64 `json:"TotalTaxDue,omitempty"`
	// TotalOverpayment applies when the total remitted exceeds the total withheld.
	TotalOverpayment *float64 `json:"TotalOverpayment,omitempty"`
	// OverPaymentType must be ALOverPaymentCredit when the overpayment is under $100.
	OverPaymentType       *ALOverPaymentType `json:"OverPaymentType,omitempty"`
	PaymentMethod         *ALPaymentMethod   `json:"PaymentMethod,omitempty"`
	IsInternationalACHTxn *bool              `json:"IsInternationalACHTxn,omitempty"`
}

// ALEFTDebitInfo holds the bank account an EFT debit payment is drawn from.
type ALEFTDebitInfo struct {
	BankAccountType *ALBankAccountType `json:"BankAccountType,omitempty"`
	// BankAccountNumber (up to 18 digits) and BankRoutingNumber (9 digits) are strings, as in
	// the API's sample request: an account number can have leading zeros and can exceed the
	// integers JSON numbers carry exactly. The field table lists them as Int.
	BankAccountNumber *string `json:"BankAccountNumber,omitempty"`
	BankRoutingNumber *string `json:"BankRoutingNumber,omitempty"`
	// PaymentDate is the date the payment is debited, MM/DD/YYYY.
	PaymentDate *string `json:"PaymentDate,omitempty"`
}

// ALFundingSource holds the payer address used to identify an International ACH Transaction.
type ALFundingSource struct {
	Address *string `json:"Address,omitempty"`
	City    *string `json:"City,omitempty"`
	State   *string `json:"State,omitempty"`
	ZipCd   *string `json:"ZipCd,omitempty"`
	ZipExtn *string `json:"ZipExtn,omitempty"`
}

// ALMonth is a month as Form A-3 spells it.
type ALMonth string

const (
	ALMonthJan ALMonth = "Jan"
	ALMonthFeb ALMonth = "Feb"
	ALMonthMar ALMonth = "Mar"
	ALMonthApr ALMonth = "Apr"
	ALMonthMay ALMonth = "May"
	ALMonthJun ALMonth = "Jun"
	ALMonthJul ALMonth = "Jul"
	ALMonthAug ALMonth = "Aug"
	ALMonthSep ALMonth = "Sep"
	ALMonthOct ALMonth = "Oct"
	ALMonthNov ALMonth = "Nov"
	ALMonthDec ALMonth = "Dec"
)

// ALOverPaymentType says whether an Alabama overpayment is refunded or credited to the next return.
type ALOverPaymentType string

const (
	ALOverPaymentRefund ALOverPaymentType = "Refund"
	ALOverPaymentCredit ALOverPaymentType = "Credit"
)

// ALPaymentMethod is how an Alabama balance due is paid.
type ALPaymentMethod string

const (
	ALPaymentMethodEFTDebit  ALPaymentMethod = "EFT_DEBIT"
	ALPaymentMethodEFTCredit ALPaymentMethod = "EFT_CREDIT"
)

// ALBankAccountType is the kind of bank account an EFT debit is drawn from.
type ALBankAccountType string

const (
	ALBankAccountChecking ALBankAccountType = "Checking"
	ALBankAccountSavings  ALBankAccountType = "Savings"
)

// Pennsylvania

// PAStateRecon holds Pennsylvania's recon return.
type PAStateRecon struct {
	REV1667 *PAFormREV1667 `json:"REV1667,omitempty"`
}

// PAFormREV1667 is Pennsylvania Form REV-1667, the annual withholding reconciliation statement.
// TaxBandits files it only through the myPATH portal.
type PAFormREV1667 struct {
	// AccountNumber is the Pennsylvania withholding ID number, 8 or 11 characters.
	AccountNumber             *string `json:"AccountNumber,omitempty"`
	NumberOfW2MyPATH          *int    `json:"NumberOfW2myPATH,omitempty"`
	NumberOfW2Others          *int    `json:"NumberOfW2Others,omitempty"`
	NumberOf1099RMyPATH       *int    `json:"NumberOf1099RmyPATH,omitempty"`
	NumberOf1099ROthers       *int    `json:"NumberOf1099ROthers,omitempty"`
	NumberOf1099NECMISCMyPATH *int    `json:"NumberOf1099NECMISCmyPATH,omitempty"`
	NumberOf1099NECMISCOthers *int    `json:"NumberOf1099NECMISCOthers,omitempty"`
	// TotalWagesAndDistribution is the total compensation, distributions and other income
	// subject to PA withholding.
	TotalWagesAndDistribution *float64          `json:"TotalWagesAndDistribution,omitempty"`
	TotalTaxWithheld          *float64          `json:"TotalTaxWithheld,omitempty"`
	WagesAndDistribution      *PAQuarterlyWages `json:"WagesAndDistribution,omitempty"`
	TaxWithheld               *PAQuarterlyTax   `json:"TaxWithheld,omitempty"`
}

// PAQuarterlyWages holds the wages, distributions and other income subject to PA withholding, by quarter.
type PAQuarterlyWages struct {
	Quarter1       *float64 `json:"Quarter1,omitempty"`
	Quarter2       *float64 `json:"Quarter2,omitempty"`
	Quarter3       *float64 `json:"Quarter3,omitempty"`
	Quarter4       *float64 `json:"Quarter4,omitempty"`
	TotalWagesPaid *float64 `json:"TotalWagesPaid,omitempty"`
}

// PAQuarterlyTax holds the PA income tax withheld, by quarter.
type PAQuarterlyTax struct {
	Quarter1         *float64 `json:"Quarter1,omitempty"`
	Quarter2         *float64 `json:"Quarter2,omitempty"`
	Quarter3         *float64 `json:"Quarter3,omitempty"`
	Quarter4         *float64 `json:"Quarter4,omitempty"`
	TotalTaxWithheld *float64 `json:"TotalTaxWithheld,omitempty"`
}

// Vermont

// VTStateRecon holds Vermont's recon return.
type VTStateRecon struct {
	WHT434 *VTFormWHT434 `json:"WHT434,omitempty"`
}

// VTFormWHT434 is Vermont Form WHT-434, the annual withholding reconciliation.
type VTFormWHT434 struct {
	// AccountNumber is the Vermont withholding ID number, formatted like "WHT12345678".
	AccountNumber *string         `json:"AccountNumber,omitempty"`
	PayFreq       *VTPayFrequency `json:"PayFreq,omitempty"`
	// IsFinalReturn is true when the business has ceased and the account should be closed.
	IsFinalReturn *bool `json:"IsFinalReturn,omitempty"`
	// OperationCeasedDt is the date the business ceased operating.
	OperationCeasedDt  *string `json:"OperationCeasedDt,omitempty"`
	IsReportingSickPay *bool   `json:"IsReportingSickPay,omitempty"`
	// AggEmployerHealthInsCoverage is the aggregate cost of employer-sponsored health coverage.
	AggEmployerHealthInsCoverage *float64 `json:"AggEmployerHealthInsCoverage,omitempty"`
	TotalNumberOfW2Forms         *int     `json:"TotalNumberOfW2Forms,omitempty"`
	TotalWagesPerW2              *float64 `json:"TotalWagesPerW2,omitempty"`
	TaxWithheldPerW2             *float64 `json:"TaxWithheldPerW2,omitempty"`
	TotalNumberOf1099Forms       *int     `json:"TotalNumberOf1099Forms,omitempty"`
	Total1099Payments            *float64 `json:"Total1099Payments,omitempty"`
	TaxWithheldPer1099           *float64 `json:"TaxWithheldPer1099,omitempty"`
	TotalTaxWithheld             *float64 `json:"TotalTaxWithheld,omitempty"`
}

// VTPayFrequency is how often Vermont withholding is paid.
type VTPayFrequency string

const (
	VTPayFrequencySemiWeekly VTPayFrequency = "SemiWeekly"
	VTPayFrequencyMonthly    VTPayFrequency = "Monthly"
	VTPayFrequencyQuarterly  VTPayFrequency = "Quarterly"
)

// West Virginia

// WVStateRecon holds West Virginia's recon return.
type WVStateRecon struct {
	IT103 *WVFormIT103 `json:"IT103,omitempty"`
}

// WVFormIT103 is West Virginia Form IT-103, the annual withholding reconciliation.
type WVFormIT103 struct {
	AccountNumber          *string            `json:"AccountNumber,omitempty"`
	NumberOf1099W2         *int               `json:"NumberOf1099W2,omitempty"`
	TotalTaxWithheld1099W2 *float64           `json:"TotalTaxWithheld1099W2,omitempty"`
	WithheldTaxDue         *WVQuarterlyTaxDue `json:"WithheldTaxDue,omitempty"`
}

// WVQuarterlyTaxDue holds the West Virginia tax due, by quarter.
type WVQuarterlyTaxDue struct {
	WVTaxQuarter1    *float64 `json:"WVTaxQuarter1,omitempty"`
	WVTaxQuarter2    *float64 `json:"WVTaxQuarter2,omitempty"`
	WVTaxQuarter3    *float64 `json:"WVTaxQuarter3,omitempty"`
	WVTaxQuarter4    *float64 `json:"WVTaxQuarter4,omitempty"`
	TotalTaxWithheld *float64 `json:"TotalTaxWithheld,omitempty"`
}
