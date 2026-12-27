package qrbill

import (
	"os"
	"testing"
)

func TestGeneratePDF(t *testing.T) {
	inv, err := New(false)
	if err != nil {
		t.Fatal(err)
	}
	inv.ReceiverIBAN = "CH44 3199 9123 0008 8901 2"
	inv.IsQrIBAN = false
	inv.ReceiverName = "Verein Prozessor"
	inv.ReceiverStreet = "Erlinsbacherstrasse"
	inv.ReceiverNumber = "34"
	inv.ReceiverZIPCode = "5000"
	inv.ReceiverPlace = "Aarau"
	inv.ReceiverCountry = "CH"
	inv.Currency = "CHF"
	inv.Amount = "120.00"
	inv.PayeeName = "Test Person"
	inv.PayeeStreet = "Teststrasse"
	inv.PayeeNumber = "1"
	inv.PayeeZIPCode = "5000"
	inv.PayeePlace = "Aarau"
	inv.PayeeCountry = "CH"
	inv.AdditionalInfo = "RG1: Lagerplaetze"

	out := "/tmp/test_qrbill.pdf"
	if err := inv.SaveAsPDF(out); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(out) })

	info, err := os.Stat(out)
	if err != nil {
		t.Fatalf("PDF not created: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("PDF is empty")
	}
	t.Logf("PDF generated: %s (%d bytes)", out, info.Size())
}
