package output

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/dev-andreas/clinance/internal/model"
)

type tableWriter struct{ precision int }

func (t tableWriter) Write(w io.Writer, r model.Result) error {

	if f := r.Finding; f != nil {
		fmt.Fprintf(w, "%s: %s\n\n", f.Label, formatFinding(*f, t.precision))
	}

	hasWithdrawals := r.TotalWithdrawn() > 0 || (r.Finding != nil && (r.Finding.Key == "required_withdrawal" || r.Finding.Key == "months_to_depletion"))

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	p := t.precision
	if hasWithdrawals {
		fmt.Fprintln(tw, "Period\tMonth\tRate %/period\tWithdrawals\tInterest\tBalance\t")
		for _, x := range r.Periods {
			fmt.Fprintf(tw, "%d\t%d\t%.*f\t%.*f\t%.*f\t%.*f\t\n",
				x.Index, x.Month, p, x.Rate*100, p, x.Withdrawals, p, x.Interest, p, x.Balance)
		}
	} else {
		fmt.Fprintln(tw, "Period\tMonth\tRate %/period\tDeposits\tInterest\tContributed\tBalance\t")
		for _, x := range r.Periods {
			fmt.Fprintf(tw, "%d\t%d\t%.*f\t%.*f\t%.*f\t%.*f\t%.*f\t\n",
				x.Index, x.Month, p, x.Rate*100, p, x.Deposits, p, x.Interest, p, x.Contributions, p, x.Balance)
		}
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if hasWithdrawals {
		_, err := fmt.Fprintf(w, "\nWithdrawn: %.*f   Interest: %.*f   Final: %.*f\n",
			p, r.TotalWithdrawn(), p, r.TotalInterest(), p, r.Final())
		return err
	}
	_, err := fmt.Fprintf(w, "\nContributed: %.*f   Interest: %.*f   Final: %.*f\n",
		p, r.TotalContributed(), p, r.TotalInterest(), p, r.Final())
	return err
}
