package htmlcomponent

import (
	"bytes"

	gomponents "maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

/*


 */

type Header struct {
	Name  AttrKey `json:"name"`
	Title string  `json:"title"`
}

func (h Header) Node() gomponents.Node {
	return html.Th(h.Name.Node(), gomponents.Text(h.Title))
}

type AttrKey string

func (ak AttrKey) Node() gomponents.Node {
	return gomponents.Attr("key", string(ak))
}

type Headers []Header

func (hs Headers) Node() gomponents.Node {
	nodes := make([]gomponents.Node, len(hs))
	for i, h := range hs {
		nodes[i] = h.Node()
	}
	return html.THead(
		html.Tr(nodes...),
	)
}

type Row struct {
	Columns Columns `json:"columns"`
	Attrs   Attrs   `json:"attrs,omitempty"`
}

func (r Row) Node() gomponents.Node {
	return html.Tr(r.Attrs.Node(), r.Columns.Node())
}

type Attr struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (a Attr) Node() gomponents.Node {
	return gomponents.Attr(a.Name, a.Value)
}

type Rows []Row

func (rs Rows) Node() gomponents.Node {
	nodes := make([]gomponents.Node, len(rs))
	for i, r := range rs {
		nodes[i] = r.Node()
	}
	return gomponents.Group(nodes)
}

type Column struct {
	Column AttrKey `json:"column"`
	Value  string  `json:"value"`
	Attrs  Attrs   `json:"attrs,omitempty"`
}

func (c Column) Node() gomponents.Node {
	return html.Td(c.Attrs.Node(), c.Column.Node(), gomponents.Text(c.Value))
}

type Columns []Column

func (cs Columns) Node() gomponents.Node {
	nodes := make([]gomponents.Node, len(cs))
	for i, c := range cs {
		nodes[i] = c.Node()
	}
	return gomponents.Group(nodes)
}

type Attrs []Attr

func (as Attrs) Node() gomponents.Node {
	nodes := make([]gomponents.Node, len(as))
	for i, a := range as {
		nodes[i] = a.Node()
	}
	return gomponents.Group(nodes)
}

type Table struct {
	Headers Headers `json:"headers"`
	Rows    Rows    `json:"rows"`
}

func (t Table) Html() string {
	return Html(t.Node())
}

func (t Table) Node() gomponents.Node {
	return html.Table(
		t.Headers.Node(),
		html.TBody(
			t.Rows.Node(),
		),
	)
}

func Html(node gomponents.Node) string {
	var bu bytes.Buffer
	err := node.Render(&bu)
	if err != nil {
		return err.Error()
	}
	return bu.String()
}

type DataTableHeaders = Headers

type DataTableRows []map[string]string

func (dtr DataTableRows) Rows(headers Headers) (rows Rows) {
	rows = make(Rows, len(dtr))
	for i, rowRecord := range dtr {
		columns := make(Columns, 0)
		for _, header := range headers {
			key := string(header.Name)
			columns = append(columns, Column{
				Column: AttrKey(key),
				Value:  rowRecord[key],
			})
		}
		rows[i] = Row{
			Columns: columns,
		}
	}

	return rows
}

type DataTable struct {
	Headers DataTableHeaders `json:"headers"`
	Rows    DataTableRows    `json:"rows"`
}

func (dt DataTable) Table() Table {
	return Table{
		Headers: Headers(dt.Headers),
		Rows:    dt.Rows.Rows(dt.Headers),
	}
}
