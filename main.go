package main

import (
	_ "embed"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/signintech/gopdf"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

//go:embed "Inter/Inter Variable/Inter.ttf"
var interFont []byte

//go:embed "Inter/Inter Hinted for Windows/Desktop/Inter-Bold.ttf"
var interBoldFont []byte

type Invoice struct {
	Id    string `json:"id" yaml:"id"`
	Title string `json:"title" yaml:"title"`

	Logo       string `json:"logo" yaml:"logo"`
	From       string `json:"from" yaml:"from"`
	Street     string `json:"street" yaml:"street"`
	City       string `json:"city" yaml:"city"`
	State      string `json:"state" yaml:"state"`
	Zip        string `json:"zip" yaml:"zip"`
	FromStreet string `json:"fromStreet" yaml:"fromStreet"`
	FromCity   string `json:"fromCity" yaml:"fromCity"`
	FromState  string `json:"fromState" yaml:"fromState"`
	FromZip    string `json:"fromZip" yaml:"fromZip"`
	To         string `json:"to" yaml:"to"`
	ToStreet   string `json:"toStreet" yaml:"toStreet"`
	ToCity     string `json:"toCity" yaml:"toCity"`
	ToState    string `json:"toState" yaml:"toState"`
	ToZip      string `json:"toZip" yaml:"toZip"`
	Date       string `json:"date" yaml:"date"`
	Due        string `json:"due" yaml:"due"`

	Items      []string  `json:"items" yaml:"items"`
	Quantities []int     `json:"quantities" yaml:"quantities"`
	Rates      []float64 `json:"rates" yaml:"rates"`

	Tax      float64 `json:"tax" yaml:"tax"`
	Discount float64 `json:"discount" yaml:"discount"`
	Currency string  `json:"currency" yaml:"currency"`

	Note string `json:"note" yaml:"note"`
}

func DefaultInvoice() Invoice {
	return Invoice{
		Id:         time.Now().Format("20060102"),
		Title:      "INVOICE",
		Rates:      []float64{25},
		Quantities: []int{2},
		Items:      []string{"Paper Cranes"},
		From:       "Project Folded, Inc.",
		To:         "Untitled Corporation, Inc.",
		Date:       time.Now().Format("Jan 02, 2006"),
		Due:        time.Now().AddDate(0, 0, 14).Format("Jan 02, 2006"),
		Tax:        0,
		Discount:   0,
		Currency:   "USD",
	}
}

var (
	importPath     string
	output         string
	file           = Invoice{}
	defaultInvoice = DefaultInvoice()
)

func init() {
	viper.AutomaticEnv()

	generateCmd.Flags().StringVar(&importPath, "import", "", "Imported file (.json/.yaml)")
	generateCmd.Flags().StringVar(&file.Id, "id", time.Now().Format("20060102"), "ID")
	generateCmd.Flags().StringVar(&file.Title, "title", "INVOICE", "Title")

	generateCmd.Flags().Float64SliceVarP(&file.Rates, "rate", "r", defaultInvoice.Rates, "Rates")
	generateCmd.Flags().IntSliceVarP(&file.Quantities, "quantity", "q", defaultInvoice.Quantities, "Quantities")
	generateCmd.Flags().StringSliceVarP(&file.Items, "item", "i", defaultInvoice.Items, "Items")

	generateCmd.Flags().StringVarP(&file.Logo, "logo", "l", defaultInvoice.Logo, "Company logo")
	generateCmd.Flags().StringVarP(&file.From, "from", "f", defaultInvoice.From, "Issuing company")
	generateCmd.Flags().StringVar(&file.Street, "street", "", "Street address")
	generateCmd.Flags().StringVar(&file.City, "city", "", "City")
	generateCmd.Flags().StringVar(&file.State, "state", "", "State")
	generateCmd.Flags().StringVar(&file.Zip, "zip", "", "Zip code")
	generateCmd.Flags().StringVar(&file.FromStreet, "fromStreet", "", "From street address")
	generateCmd.Flags().StringVar(&file.FromCity, "fromCity", "", "From city")
	generateCmd.Flags().StringVar(&file.FromState, "fromState", "", "From state")
	generateCmd.Flags().StringVar(&file.FromZip, "fromZip", "", "From zip code")
	generateCmd.Flags().StringVarP(&file.To, "to", "t", defaultInvoice.To, "Recipient company")
	generateCmd.Flags().StringVar(&file.ToStreet, "toStreet", "", "To street address")
	generateCmd.Flags().StringVar(&file.ToCity, "toCity", "", "To city")
	generateCmd.Flags().StringVar(&file.ToState, "toState", "", "To state")
	generateCmd.Flags().StringVar(&file.ToZip, "toZip", "", "To zip code")
	generateCmd.Flags().StringVar(&file.Date, "date", defaultInvoice.Date, "Date")
	generateCmd.Flags().StringVar(&file.Due, "due", defaultInvoice.Due, "Payment due date")

	generateCmd.Flags().Float64Var(&file.Tax, "tax", defaultInvoice.Tax, "Tax")
	generateCmd.Flags().Float64VarP(&file.Discount, "discount", "d", defaultInvoice.Discount, "Discount")
	generateCmd.Flags().StringVarP(&file.Currency, "currency", "c", defaultInvoice.Currency, "Currency")

	generateCmd.Flags().StringVarP(&file.Note, "note", "n", "", "Note")
	generateCmd.Flags().StringVarP(&output, "output", "o", "invoice.pdf", "Output file (.pdf)")
}

var rootCmd = &cobra.Command{
	Use:   "invoice",
	Short: "Generate invoices from the command line",
	Long: `Invoice generates professional PDF invoices from the command line.

You can create invoices using command-line flags or by importing a JSON/YAML configuration file.

Examples:
  # Generate invoice with command-line flags
  invoice generate --from "Company Name" --to "Client Name" --item "Service" --rate 100

  # Generate invoice from JSON configuration
  invoice generate --import config.json --output invoice.pdf

For more information about a command, use:
  invoice <command> --help`,
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate an invoice",
	Long:  `Generate an invoice`,
	RunE: func(cmd *cobra.Command, args []string) error {

		if importPath != "" {
			err := importData(importPath, &file, cmd.Flags())
			if err != nil {
				return err
			}
		}

		// Map simple address fields to from address fields if from fields are not set
		if file.Street != "" && file.FromStreet == "" {
			file.FromStreet = file.Street
		}
		if file.City != "" && file.FromCity == "" {
			file.FromCity = file.City
		}
		if file.State != "" && file.FromState == "" {
			file.FromState = file.State
		}
		if file.Zip != "" && file.FromZip == "" {
			file.FromZip = file.Zip
		}

		pdf := gopdf.GoPdf{}
		pdf.Start(gopdf.Config{
			PageSize: *gopdf.PageSizeA4,
		})
		pdf.SetMargins(40, 40, 40, 40)
		pdf.AddPage()
		err := pdf.AddTTFFontData("Inter", interFont)
		if err != nil {
			return err
		}

		err = pdf.AddTTFFontData("Inter-Bold", interBoldFont)
		if err != nil {
			return err
		}

		writeLogo(&pdf, file.Logo, file.From, file.FromStreet, file.FromCity, file.FromState, file.FromZip)
		writeTitle(&pdf, file.Title, file.Id, file.Date)
		writeBillTo(&pdf, file.To, file.ToStreet, file.ToCity, file.ToState, file.ToZip)
		writeHeaderRow(&pdf)
		subtotal := 0.0
		for i := range file.Items {
			q := 1
			if len(file.Quantities) > i {
				q = file.Quantities[i]
			}

			r := 0.0
			if len(file.Rates) > i {
				r = file.Rates[i]
			}

			writeRow(&pdf, file.Items[i], q, r)
			subtotal += float64(q) * r
		}
		if file.Note != "" {
			writeNotes(&pdf, file.Note)
		}
		writeTotals(&pdf, subtotal, subtotal*file.Tax, subtotal*file.Discount)
		if file.Due != "" {
			writeDueDate(&pdf, file.Due)
		}
		writeFooter(&pdf, file.Id)
		output = strings.TrimSuffix(output, ".pdf") + ".pdf"
		err = pdf.WritePdf(output)
		if err != nil {
			return err
		}

		fmt.Printf("Generated %s\n", output)

		return nil
	},
}

func main() {
	rootCmd.AddCommand(generateCmd)
	err := rootCmd.Execute()
	if err != nil {
		log.Fatal(err)
	}
}
