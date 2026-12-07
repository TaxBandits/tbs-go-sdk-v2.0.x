package dtos

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// The v2.0.0 docs' sample StateReconData for each state, with three adjustments: unset fields are
// omitted rather than null, Vermont's booleans are JSON booleans (the sample shows "True",
// while the field table types them Boolean), and Alabama's EFTDebitInfo and FundingSource sit
// directly under FormA3, where the API reads them.
var docsReconSamples = map[string]string{
	"AL": `{"AL":{"FormA3":{
		"AccountNumber":"0000123456","NumberOf1099W2":23,
		"IncomeTaxWithheldAndRemitt":[{"Month":"Jan","TaxWithheld":200,"TaxPaid":100},{"Month":"Feb","TaxWithheld":200,"TaxPaid":100}],
		"PaymentDetails":{"TotalTaxRemitt":1400,"TotalTaxWithheld1099W2":2400,"TotalTaxDue":1000,"TotalOverpayment":0,
			"PaymentMethod":"EFT_DEBIT","IsInternationalACHTxn":true},
		"EFTDebitInfo":{"BankAccountType":"Checking","BankAccountNumber":"326554215487545123","BankRoutingNumber":"983265858",
			"PaymentDate":"01/12/2024"},
		"FundingSource":{"Address":"123 Main Road","City":"Doltan","State":"AL","ZipCd":"12345","ZipExtn":"2334"}}}}`,
	"PA": `{"PA":{"REV1667":{
		"AccountNumber":"12345678","NumberOfW2myPATH":0,"NumberOfW2Others":0,"NumberOf1099RmyPATH":0,"NumberOf1099ROthers":0,
		"NumberOf1099NECMISCmyPATH":1,"NumberOf1099NECMISCOthers":0,"TotalWagesAndDistribution":4900,"TotalTaxWithheld":294,
		"WagesAndDistribution":{"Quarter1":4900,"Quarter2":0,"Quarter3":0,"Quarter4":0,"TotalWagesPaid":4900},
		"TaxWithheld":{"Quarter1":294,"Quarter2":0,"Quarter3":0,"Quarter4":0,"TotalTaxWithheld":294}}}}`,
	"VT": `{"VT":{"WHT434":{
		"AccountNumber":"WHT98765101","PayFreq":"Monthly","IsFinalReturn":true,"OperationCeasedDt":"07/10/2025",
		"IsReportingSickPay":true,"AggEmployerHealthInsCoverage":210,"TotalNumberOfW2Forms":15,"TotalWagesPerW2":1000,
		"TaxWithheldPerW2":200,"TotalNumberOf1099Forms":16,"Total1099Payments":1000,"TaxWithheldPer1099":201,"TotalTaxWithheld":401}}}`,
	"WV": `{"WV":{"IT103":{
		"AccountNumber":"9999999","NumberOf1099W2":23,"TotalTaxWithheld1099W2":400,
		"WithheldTaxDue":{"WVTaxQuarter1":100,"WVTaxQuarter2":100,"WVTaxQuarter3":100,"WVTaxQuarter4":100,"TotalTaxWithheld":400}}}}`,
}

func decodeJSON(t *testing.T, data []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("invalid JSON %s: %v", data, err)
	}
	return v
}

// TestStateReconMatchesTheDocumentedSamples — every field of each state's documented sample must
// land in the model and come back out under the same JSON name, including the zeros.
func TestStateReconMatchesTheDocumentedSamples(t *testing.T) {
	for state, sample := range docsReconSamples {
		t.Run(state, func(t *testing.T) {
			var recon StateRecon
			decoder := json.NewDecoder(strings.NewReader(sample))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&recon); err != nil {
				t.Fatalf("the documented sample does not fit the model: %v", err)
			}

			out, err := json.Marshal(recon)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got, want := decodeJSON(t, out), decodeJSON(t, []byte(sample)); !reflect.DeepEqual(got, want) {
				t.Errorf("round trip changed the payload:\n got  %s\n want %s", out, sample)
			}
		})
	}
}

func TestStateReconDecodesIntoTypedFields(t *testing.T) {
	var recon StateRecon
	for _, sample := range docsReconSamples {
		if err := json.Unmarshal([]byte(sample), &recon); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if got := recon.AL.FormA3.EFTDebitInfo.BankAccountNumber; got == nil || *got != "326554215487545123" {
		t.Errorf("AL BankAccountNumber = %v, want all 18 digits", got)
	}
	if got := recon.AL.FormA3.IncomeTaxWithheldAndRemitt[1].Month; got == nil || *got != ALMonthFeb {
		t.Errorf("AL Month = %v, want Feb", got)
	}
	if got := recon.PA.REV1667.NumberOf1099NECMISCMyPATH; got == nil || *got != 1 {
		t.Errorf("PA NumberOf1099NECMISCmyPATH = %v, want 1", got)
	}
	if got := recon.VT.WHT434.PayFreq; got == nil || *got != VTPayFrequencyMonthly {
		t.Errorf("VT PayFreq = %v, want Monthly", got)
	}
	if got := recon.WV.IT103.WithheldTaxDue.TotalTaxWithheld; got == nil || *got != 400 {
		t.Errorf("WV TotalTaxWithheld = %v, want 400", got)
	}
}

// TestStateReconIsATopLevelRequestField — the API reads StateReconData only at the top level of
// the 1099-NEC and 1099-MISC requests.
func TestStateReconIsATopLevelRequestField(t *testing.T) {
	count := 1
	recon := StateRecon{WV: &WVStateRecon{IT103: &WVFormIT103{NumberOf1099W2: &count}}}

	for name, request := range map[string]any{
		"NEC":  Form1099NecCreateRequest{StateReconData: &recon},
		"MISC": Form1099MiscCreateRequest{StateReconData: &recon},
	} {
		out, err := json.Marshal(request)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
		var sent struct {
			StateReconData json.RawMessage `json:"StateReconData"`
		}
		_ = json.Unmarshal(out, &sent)
		if string(sent.StateReconData) != `{"WV":{"IT103":{"NumberOf1099W2":1}}}` {
			t.Errorf("%s StateReconData = %s, want the WV block at the top level", name, sent.StateReconData)
		}
	}
}

// TestStateReconOmittedWhenUnset — a request without recon data must not send a null
// StateReconData key.
func TestStateReconOmittedWhenUnset(t *testing.T) {
	for name, value := range map[string]any{
		"NEC request":  Form1099NecCreateRequest{},
		"MISC request": Form1099MiscCreateRequest{},
	} {
		out, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
		var sent map[string]any
		_ = json.Unmarshal(out, &sent)
		if _, present := sent["StateReconData"]; present {
			t.Errorf("%s body = %s, want no StateReconData key", name, out)
		}
	}
}

// TestGetResponseCarriesStateReconPerSubmission — Get returns StateReconData once per
// Form1099Records entry, not inside each ReturnData record.
func TestGetResponseCarriesStateReconPerSubmission(t *testing.T) {
	body := `{"Form1099Records":[{"ReturnData":[{"SequenceId":"1"}],"StateReconData":` + docsReconSamples["WV"] + `}]}`

	var nec GetForm1099NecResponse
	var misc GetForm1099MiscResponse
	for name, target := range map[string]any{"NEC": &nec, "MISC": &misc} {
		if err := json.Unmarshal([]byte(body), target); err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
	}

	if recon := nec.Form1099Records[0].StateReconData; recon == nil || recon.WV == nil || *recon.WV.IT103.AccountNumber != "9999999" {
		t.Errorf("NEC StateReconData = %+v, want the WV block", recon)
	}
	if recon := misc.Form1099Records[0].StateReconData; recon == nil || recon.WV == nil {
		t.Errorf("MISC StateReconData = %+v, want the WV block", recon)
	}
}

// TestReturnManifestDropsIsPostal — IsPostal is not a v2.0.0 request field. A client that
// still sends it must not have it forwarded, and the documented fields must pass through.
func TestReturnManifestDropsIsPostal(t *testing.T) {
	var manifest ReturnManifest
	body := `{"IsPostal":true,"IsFederal":true,"IsDistribution":true,"DistributionDetails":{"DistributionType":"POSTAL_ONLY","PostalType":"USPS_FIRST_CLASS"}}`
	if err := json.Unmarshal([]byte(body), &manifest); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out, _ := json.Marshal(manifest)
	var sent map[string]any
	_ = json.Unmarshal(out, &sent)
	if _, present := sent["IsPostal"]; present {
		t.Errorf("body = %s, want no IsPostal key", out)
	}
	if sent["IsFederal"] != true || sent["IsDistribution"] != true || sent["DistributionDetails"] == nil {
		t.Errorf("body = %s, want the documented fields unchanged", out)
	}
}

func TestListPostalStatusFilterIsTyped(t *testing.T) {
	req := List1099UtilityRequest{Distribution: &ListDistributionReq{
		PostalStatus: []PostalStatus{PostalStatusMailed, PostalStatusHandedOverToUSPS},
	}}
	out, _ := json.Marshal(req)
	if want := `{"Distribution":{"PostalStatus":["MAILED","HANDED_OVER_TO_USPS"]}}`; string(out) != want {
		t.Errorf("body = %s, want %s", out, want)
	}
}
