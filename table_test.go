package htmlcomponent_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/c2fo/testify/require"
	"github.com/suifengpiao14/htmlcomponent"
)

func TestTable(t *testing.T) {
	table := htmlcomponent.Table{}
	s := `{
	"headers": [
		{"name":"id","title":"ID"},
		{"name":"title","title":"名称"}
	],
	"rows":[
{
	"columns":[{"name":"id","value":"1"},{"name":"value","value":"张三","attrs":[
{"name":"class","value":"text-success"}
	]}]
}

	]
}`
	/*
	   <table>
	   <thead>
	   <tr>
	   <th key="id">ID</th>
	   <th key="title">名称</th>
	   </tr>
	   </thead>
	   <tbody>
	   <tr>
	   <td key="id">1</td>
	   <td class="text-success" key="value">张三</td>
	   </tr>
	   </tbody>
	   </table>
	*/
	err := json.Unmarshal([]byte(s), &table)
	require.NoError(t, err)
	fmt.Println(table.Html())
}

func TestDataTable(t *testing.T) {
	table := htmlcomponent.DataTable{}
	s := `{
	"headers": [
		{"name":"id","title":"ID"},
		{"name":"title","title":"名称"}
	],
	"rows":[
{"name":"id","value":"1"},{"name":"value","value":"张三"}

	]
}`
	/*
	   <table>
	   <thead>
	   <tr><th key="id">ID</th><th key="title">名称</th></tr>
	   </thead>
	   <tbody><tr>
	   <td key="id"></td><td key="title"></td></tr><tr><td key="id"></td><td key="title"></td></tr></tbody></table>
	*/

	err := json.Unmarshal([]byte(s), &table)
	require.NoError(t, err)
	fmt.Println(table.Table().Html())
}
