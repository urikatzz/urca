package checks

import (
	"reflect"
	"testing"
)

func TestPullRequest(t *testing.T) {
	report, err := parsePullRequest([]byte(`{"number":7,"title":"Add","state":"OPEN","isDraft":true,"mergeable":"MERGEABLE","reviewDecision":"","url":"https://x/7",
		"statusCheckRollup":[
		{"__typename":"CheckRun","name":"build","workflowName":"CI","status":"COMPLETED","conclusion":"SUCCESS","detailsUrl":"https://x/1"},
		{"__typename":"CheckRun","name":"test","workflowName":"CI","status":"IN_PROGRESS","conclusion":"","detailsUrl":"https://x/2"},
		{"__typename":"StatusContext","context":"deploy","state":"FAILURE","targetUrl":"https://x/3"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Check{{"build", "CI", Passed, "https://x/1"}, {"test", "CI", Running, "https://x/2"}, {"deploy", "", Failed, "https://x/3"}}
	if !reflect.DeepEqual(report.Checks, want) || report.PullRequest.Number != 7 || !report.PullRequest.Draft {
		t.Fatalf("%+v %+v", report.PullRequest, report.Checks)
	}
}

func TestRuns(t *testing.T) {
	report, err := parseRuns([]byte(`[{"name":"CI","displayTitle":"Fix","status":"completed","conclusion":"skipped","url":"https://x/1"}]`))
	if err != nil || report.PullRequest != nil || !reflect.DeepEqual(report.Checks, []Check{{"CI", "Fix", Skipped, "https://x/1"}}) {
		t.Fatalf("%+v %v", report, err)
	}
}
