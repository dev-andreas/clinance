package output

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/dev-andreas/finance-planner/internal/model"
)

type tableWriter struct{ precision int }

func (t tableWriter) Write(w io.Writer, r model.Result) error {

	if f := r.Finding; f != nil {
		fmt.Fprintf(w, "%s: %s\n\n", f.Label, formatFinding(*f, t.precision))
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	p := t.precision
	fmt.Fprintln(tw, "Period\tMonth\tRate %\tDeposits\tInterest\tContributed\tBalance\t")
	for _, x := range r.Periods {
		fmt.Fprintf(tw, "%d\t%d\t%.*f\t%.*f\t%.*f\t%.*f\t%.*f\t\n",
			x.Index, x.Month, p, x.Rate*100, p, x.Deposits, p, x.Interest, p, x.Contributions, p, x.Balance)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "\nContributed: %.*f   Interest: %.*f   Final: %.*f\n",
		p, r.TotalContributed(), p, r.TotalInterest(), p, r.Final())
	return err
}
