package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type credentials struct {
	username string
	password string
}

type response struct {
	status int
	body   []byte
	value  any
}

type runner struct {
	base    string
	grpc    string
	proto   string
	client  *http.Client
	a       credentials
	b       credentials
	runID   string
	verbose bool
}

type checkResult struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail,omitempty"`
}

func main() {
	var (
		base      = flag.String("http", env("DEMO_HTTP", "http://localhost:8080"), "HTTP server base URL")
		grpcAddr  = flag.String("grpc", env("DEMO_GRPC", "localhost:8081"), "gRPC server address")
		protoPath = flag.String("proto", "", "canonical service.proto path")
		userA     = flag.String("user-a", os.Getenv("DEMO_USER_A"), "first test credential as username:password")
		userB     = flag.String("user-b", os.Getenv("DEMO_USER_B"), "second test credential as username:password")
		timeout   = flag.Duration("timeout", 10*time.Second, "per-request timeout")
		wait      = flag.Duration("wait", 15*time.Second, "time to wait for /healthz")
		jsonOut   = flag.Bool("json", false, "emit machine-readable JSON results")
		verbose   = flag.Bool("v", false, "print request details")
	)
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "HTTP and gRPC conformance runner for the backend API demo\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: apitest --user-a user:password --user-b user:password [options]\n\n")
		flag.PrintDefaults()
		fmt.Fprintf(flag.CommandLine.Output(), "Credentials may also be supplied with DEMO_USER_A and DEMO_USER_B.\n")
	}
	flag.Parse()

	a, err := parseCredentials(*userA)
	if err != nil {
		fatal("--user-a: %v", err)
	}
	b, err := parseCredentials(*userB)
	if err != nil {
		fatal("--user-b: %v", err)
	}
	baseURL, err := normalizeURL(*base)
	if err != nil {
		fatal("--http: %v", err)
	}

	r := &runner{
		base:    baseURL,
		grpc:    *grpcAddr,
		proto:   *protoPath,
		client:  &http.Client{Timeout: *timeout},
		a:       a,
		b:       b,
		runID:   runID(),
		verbose: *verbose,
	}
	if err := r.waitForHealth(*wait); err != nil {
		fatal("server is not healthy: %v", err)
	}

	results := r.run()
	if *jsonOut {
		_ = json.NewEncoder(os.Stdout).Encode(results)
	} else {
		passed := 0
		for _, result := range results {
			if result.Passed {
				passed++
				fmt.Printf("PASS %-32s %s\n", result.Name, result.Detail)
			} else {
				fmt.Printf("FAIL %-32s %s\n", result.Name, result.Detail)
			}
		}
		fmt.Printf("\n%d/%d checks passed\n", passed, len(results))
	}
	for _, result := range results {
		if !result.Passed {
			os.Exit(1)
		}
	}
}

func (r *runner) run() []checkResult {
	var results []checkResult
	checks := []struct {
		name string
		fn   func() error
	}{
		{"healthz", r.healthz},
		{"readyz", r.readyz},
		{"missing credentials", r.missingCredentials},
		{"invalid credentials", r.invalidCredentials},
		{"profile read and update", r.profile},
		{"list validation", r.listValidation},
		{"list create/read/update", r.listLifecycle},
		{"list pagination stability", r.listPagination},
		{"task lifecycle", r.taskLifecycle},
		{"task filters and pagination", r.taskPagination},
		{"ownership isolation", r.ownership},
		{"overview aggregate", r.overview},
		{"list cascade and cache invalidation", r.cascadeAndInvalidation},
		{"gRPC authentication and operations", r.grpcConformance},
	}
	for _, check := range checks {
		err := check.fn()
		result := checkResult{Name: check.name, Passed: err == nil}
		if err != nil {
			result.Detail = err.Error()
		} else {
			result.Detail = "ok"
		}
		results = append(results, result)
	}
	return results
}

func (r *runner) healthz() error {
	res, err := r.call(http.MethodGet, "/healthz", credentials{})
	if err != nil {
		return err
	}
	if res.status != http.StatusOK {
		return fmt.Errorf("expected 200, got %d", res.status)
	}
	if status, ok := stringValue(res.value, "status"); !ok || status != "ok" {
		return fmt.Errorf("expected {status: ok}, got %s", stringify(res.value))
	}
	return nil
}

func (r *runner) readyz() error {
	res, err := r.call(http.MethodGet, "/readyz", credentials{})
	if err != nil {
		return err
	}
	if res.status != http.StatusOK {
		return fmt.Errorf("expected 200, got %d", res.status)
	}
	for key, want := range map[string]string{"status": "ready", "postgres": "up", "redis": "up"} {
		if got, ok := stringValue(res.value, key); !ok || got != want {
			return fmt.Errorf("expected %s=%q, got %s", key, want, stringify(res.value))
		}
	}
	return nil
}

func (r *runner) missingCredentials() error {
	res, err := r.call(http.MethodGet, "/me", credentials{})
	if err != nil {
		return err
	}
	return expectError(res, http.StatusUnauthorized)
}

func (r *runner) invalidCredentials() error {
	res, err := r.call(http.MethodGet, "/me", credentials{username: r.a.username, password: r.a.password + "-invalid"})
	if err != nil {
		return err
	}
	return expectError(res, http.StatusUnauthorized)
}

func (r *runner) profile() error {
	res, err := r.call(http.MethodGet, "/me", r.a)
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return err
	}
	user, ok := objectValue(res.value, "user")
	if !ok {
		return errors.New("response missing user")
	}
	original, ok := stringValue(user, "display_name")
	if !ok {
		return errors.New("user missing display_name")
	}
	if got, _ := stringValue(user, "username"); got != r.a.username {
		return fmt.Errorf("expected username %q, got %q", r.a.username, got)
	}
	if res, err = r.callJSON(http.MethodPatch, "/me", r.a, map[string]string{"display_name": "   "}); err != nil {
		return err
	}
	if err := expectValidation(res); err != nil {
		return fmt.Errorf("blank display_name: %w", err)
	}
	changed := "tier1-" + r.runID
	res, err = r.callJSON(http.MethodPatch, "/me", r.a, map[string]string{"display_name": changed})
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return err
	}
	if got, _ := stringValueNested(res.value, "user", "display_name"); got != changed {
		return fmt.Errorf("update response has display_name %q", got)
	}
	defer func() { _, _ = r.callJSON(http.MethodPatch, "/me", r.a, map[string]string{"display_name": original}) }()
	return nil
}

func (r *runner) listValidation() error {
	for _, name := range []string{"", "   ", strings.Repeat("x", 256)} {
		res, err := r.callJSON(http.MethodPost, "/lists", r.a, map[string]string{"name": name})
		if err != nil {
			return err
		}
		if err := expectValidation(res); err != nil {
			return fmt.Errorf("name length %d: %w", len(name), err)
		}
	}
	res, err := r.callWithBody(http.MethodPost, "/lists", r.a, []byte("{"))
	if err != nil {
		return err
	}
	if err := expectError(res, http.StatusBadRequest); err != nil {
		return fmt.Errorf("malformed JSON: %w", err)
	}
	return nil
}

func (r *runner) listLifecycle() error {
	name := "tier1-list-" + r.runID
	res, err := r.callJSON(http.MethodPost, "/lists", r.a, map[string]string{"name": name})
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusCreated); err != nil {
		return err
	}
	id, err := resourceID(res.value, "todo_list")
	if err != nil {
		return err
	}
	res, err = r.call(http.MethodGet, "/lists/"+id, r.a)
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return err
	}
	if got, _ := stringValueNested(res.value, "todo_list", "name"); got != name {
		return fmt.Errorf("read returned name %q", got)
	}
	updated := name + "-updated"
	res, err = r.callJSON(http.MethodPatch, "/lists/"+id, r.a, map[string]string{"name": updated})
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return err
	}
	if got, _ := stringValueNested(res.value, "todo_list", "name"); got != updated {
		return fmt.Errorf("update returned name %q", got)
	}
	return nil
}

func (r *runner) listPagination() error {
	for i := 0; i < 3; i++ {
		res, err := r.callJSON(http.MethodPost, "/lists", r.a, map[string]string{"name": fmt.Sprintf("tier1-page-%s-%d", r.runID, i)})
		if err != nil {
			return err
		}
		if err := expectStatus(res, http.StatusCreated); err != nil {
			return err
		}
	}
	filter := url.QueryEscape("tier1-page-" + r.runID)
	first, err := r.walkLists(2, filter)
	if err != nil {
		return err
	}
	second, err := r.walkLists(2, filter)
	if err != nil {
		return err
	}
	if !sameStrings(first, second) || len(first) < 3 {
		return fmt.Errorf("pagination is not stable: first=%v second=%v", first, second)
	}
	for _, size := range []int{0, 101} {
		res, err := r.call(http.MethodGet, "/lists?page_size="+strconv.Itoa(size), r.a)
		if err != nil {
			return err
		}
		if !isValidationStatus(res.status) {
			return fmt.Errorf("page_size=%d: expected validation error, got %d", size, res.status)
		}
		if err := validateErrorBody(res.value); err != nil {
			return fmt.Errorf("page_size=%d: %w", size, err)
		}
	}
	res, err := r.call(http.MethodGet, "/lists?page_token=not-a-valid-cursor", r.a)
	if err != nil {
		return err
	}
	if err := expectValidation(res); err != nil {
		return fmt.Errorf("invalid page_token: %w", err)
	}
	return nil
}

func (r *runner) walkLists(pageSize int, nameFilter string) ([]string, error) {
	var token string
	var ids []string
	for page := 0; page < 1000; page++ {
		path := "/lists?page_size=" + strconv.Itoa(pageSize) + "&sort=created_at&order=desc&name=" + nameFilter
		if token != "" {
			path += "&page_token=" + url.QueryEscape(token)
		}
		res, err := r.call(http.MethodGet, path, r.a)
		if err != nil {
			return nil, err
		}
		if err := expectStatus(res, http.StatusOK); err != nil {
			return nil, err
		}
		items, ok := arrayValue(res.value, "items")
		if !ok || len(items) > pageSize {
			return nil, fmt.Errorf("invalid page items")
		}
		for _, item := range items {
			id, ok := stringValue(item, "id")
			if !ok || contains(ids, id) {
				return nil, fmt.Errorf("duplicate or invalid list ID %q", id)
			}
			ids = append(ids, id)
		}
		next, ok := stringValue(res.value, "next_page_token")
		if !ok || next == "" {
			return ids, nil
		}
		token = next
	}
	return nil, errors.New("pagination exceeded 1000 pages")
}

func (r *runner) taskLifecycle() error {
	listID, err := r.createList("tier1-task-list-" + r.runID)
	if err != nil {
		return err
	}
	taskPath := "/lists/" + listID + "/tasks"
	res, err := r.callJSON(http.MethodPost, taskPath, r.a, map[string]string{"title": "first task"})
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusCreated); err != nil {
		return err
	}
	taskID, err := resourceID(res.value, "task")
	if err != nil {
		return err
	}
	for _, title := range []string{"", "   ", strings.Repeat("x", 256)} {
		res, err := r.callJSON(http.MethodPost, taskPath, r.a, map[string]string{"title": title})
		if err != nil {
			return err
		}
		if err := expectValidation(res); err != nil {
			return fmt.Errorf("title length %d: %w", len(title), err)
		}
	}
	res, err = r.callJSON(http.MethodPost, "/lists/00000000-0000-0000-0000-000000000000/tasks", r.a, map[string]string{"title": "missing parent"})
	if err != nil {
		return err
	}
	if err := expectError(res, http.StatusNotFound); err != nil {
		return fmt.Errorf("missing parent list: %w", err)
	}
	res, err = r.call(http.MethodGet, "/tasks/"+taskID, r.a)
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return err
	}
	res, err = r.callJSON(http.MethodPatch, "/tasks/"+taskID, r.a, map[string]any{"title": "updated task", "completed": true})
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return err
	}
	if got, _ := stringValueNested(res.value, "task", "title"); got != "updated task" {
		return fmt.Errorf("update returned title %q", got)
	}
	res, err = r.call(http.MethodDelete, "/tasks/"+taskID, r.a)
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusNoContent); err != nil {
		return err
	}
	res, err = r.call(http.MethodGet, "/tasks/"+taskID, r.a)
	if err != nil {
		return err
	}
	return expectError(res, http.StatusNotFound)
}

func (r *runner) taskPagination() error {
	listID, err := r.createList("tier1-task-page-" + r.runID)
	if err != nil {
		return err
	}
	for i := 0; i < 7; i++ {
		res, err := r.callJSON(http.MethodPost, "/lists/"+listID+"/tasks", r.a, map[string]string{"title": fmt.Sprintf("filter-%d", i)})
		if err != nil {
			return err
		}
		if err := expectStatus(res, http.StatusCreated); err != nil {
			return err
		}
		if i%2 == 0 {
			id, err := resourceID(res.value, "task")
			if err != nil {
				return err
			}
			res, err = r.callJSON(http.MethodPatch, "/tasks/"+id, r.a, map[string]bool{"completed": true})
			if err != nil {
				return err
			}
			if err := expectStatus(res, http.StatusOK); err != nil {
				return err
			}
		}
	}
	ids, err := r.walkTasks(listID, 2, "")
	if err != nil {
		return err
	}
	if len(ids) != 7 || len(unique(ids)) != 7 {
		return fmt.Errorf("expected 7 unique paginated tasks, got %d", len(ids))
	}
	res, err := r.call(http.MethodGet, "/lists/"+listID+"/tasks?completed=true", r.a)
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return err
	}
	items, _ := arrayValue(res.value, "items")
	if len(items) != 4 {
		return fmt.Errorf("completed filter returned %d items, expected 4", len(items))
	}
	res, err = r.call(http.MethodGet, "/lists/"+listID+"/tasks?title=FILTER-1", r.a)
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return err
	}
	items, _ = arrayValue(res.value, "items")
	if len(items) != 1 {
		return fmt.Errorf("case-insensitive title filter returned %d items", len(items))
	}
	return nil
}

func (r *runner) walkTasks(listID string, pageSize int, filter string) ([]string, error) {
	var token string
	var ids []string
	for page := 0; page < 1000; page++ {
		path := "/lists/" + listID + "/tasks?page_size=" + strconv.Itoa(pageSize) + "&sort=created_at&order=desc" + filter
		if token != "" {
			path += "&page_token=" + url.QueryEscape(token)
		}
		res, err := r.call(http.MethodGet, path, r.a)
		if err != nil {
			return nil, err
		}
		if err := expectStatus(res, http.StatusOK); err != nil {
			return nil, err
		}
		items, ok := arrayValue(res.value, "items")
		if !ok || len(items) > pageSize {
			return nil, errors.New("invalid task page")
		}
		for _, item := range items {
			id, ok := stringValue(item, "id")
			if !ok || contains(ids, id) {
				return nil, fmt.Errorf("duplicate or invalid task ID %q", id)
			}
			ids = append(ids, id)
		}
		next, ok := stringValue(res.value, "next_page_token")
		if !ok || next == "" {
			return ids, nil
		}
		token = next
	}
	return nil, errors.New("pagination exceeded 1000 pages")
}

func (r *runner) ownership() error {
	listID, err := r.createList("tier1-private-" + r.runID)
	if err != nil {
		return err
	}
	res, err := r.callJSON(http.MethodPost, "/lists/"+listID+"/tasks", r.a, map[string]string{"title": "private task"})
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusCreated); err != nil {
		return err
	}
	taskID, err := resourceID(res.value, "task")
	if err != nil {
		return err
	}
	for _, request := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/lists/" + listID, nil},
		{http.MethodPatch, "/lists/" + listID, map[string]string{"name": "hijacked"}},
		{http.MethodDelete, "/lists/" + listID, nil},
		{http.MethodGet, "/tasks/" + taskID, nil},
		{http.MethodPatch, "/tasks/" + taskID, map[string]bool{"completed": true}},
		{http.MethodDelete, "/tasks/" + taskID, nil},
		{http.MethodPost, "/lists/" + listID + "/tasks", map[string]string{"title": "hijacked"}},
	} {
		res, err := r.callJSON(request.method, request.path, r.b, request.body)
		if err != nil {
			return err
		}
		if err := expectError(res, http.StatusNotFound); err != nil {
			return fmt.Errorf("%s %s: %w", request.method, request.path, err)
		}
	}
	res, err = r.call(http.MethodGet, "/lists?name="+url.QueryEscape("tier1-private-"+r.runID), r.b)
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return err
	}
	items, ok := arrayValue(res.value, "items")
	if !ok || len(items) != 0 {
		return fmt.Errorf("other user's list appeared in filtered listing")
	}
	return nil
}

func (r *runner) overview() error {
	before, err := r.overviewValue()
	if err != nil {
		return err
	}
	listID, err := r.createList("tier1-overview-" + r.runID)
	if err != nil {
		return err
	}
	for i := 0; i < 3; i++ {
		res, err := r.callJSON(http.MethodPost, "/lists/"+listID+"/tasks", r.a, map[string]string{"title": fmt.Sprintf("overview-%d", i)})
		if err != nil {
			return err
		}
		if err := expectStatus(res, http.StatusCreated); err != nil {
			return err
		}
		if i == 0 {
			id, err := resourceID(res.value, "task")
			if err != nil {
				return err
			}
			res, err = r.callJSON(http.MethodPatch, "/tasks/"+id, r.a, map[string]bool{"completed": true})
			if err != nil {
				return err
			}
			if err := expectStatus(res, http.StatusOK); err != nil {
				return err
			}
		}
	}
	after, err := r.overviewValue()
	if err != nil {
		return err
	}
	for key, delta := range map[string]int{"list_count": 1, "task_count": 3, "completed_task_count": 1} {
		if after[key] != before[key]+delta {
			return fmt.Errorf("%s: before=%d after=%d", key, before[key], after[key])
		}
	}
	res, err := r.call(http.MethodDelete, "/lists/"+listID, r.a)
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusNoContent); err != nil {
		return err
	}
	return nil
}

func (r *runner) cascadeAndInvalidation() error {
	listID, err := r.createList("tier1-delete-" + r.runID)
	if err != nil {
		return err
	}
	res, err := r.callJSON(http.MethodPost, "/lists/"+listID+"/tasks", r.a, map[string]string{"title": "must cascade"})
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusCreated); err != nil {
		return err
	}
	taskID, err := resourceID(res.value, "task")
	if err != nil {
		return err
	}
	// Prime both likely cache entries before deleting the parent.
	for _, path := range []string{"/lists/" + listID, "/tasks/" + taskID} {
		res, err = r.call(http.MethodGet, path, r.a)
		if err != nil {
			return err
		}
		if err := expectStatus(res, http.StatusOK); err != nil {
			return err
		}
	}
	res, err = r.call(http.MethodDelete, "/lists/"+listID, r.a)
	if err != nil {
		return err
	}
	if err := expectStatus(res, http.StatusNoContent); err != nil {
		return err
	}
	for _, path := range []string{"/lists/" + listID, "/tasks/" + taskID} {
		res, err = r.call(http.MethodGet, path, r.a)
		if err != nil {
			return err
		}
		if err := expectError(res, http.StatusNotFound); err != nil {
			return fmt.Errorf("cascade/invalidation %s: %w", path, err)
		}
	}
	return nil
}

func (r *runner) overviewValue() (map[string]int, error) {
	res, err := r.call(http.MethodGet, "/me/overview", r.a)
	if err != nil {
		return nil, err
	}
	if err := expectStatus(res, http.StatusOK); err != nil {
		return nil, err
	}
	overview, ok := objectValue(res.value, "overview")
	if !ok {
		return nil, errors.New("overview response missing overview")
	}
	result := make(map[string]int)
	for _, key := range []string{"list_count", "task_count", "completed_task_count"} {
		value, ok := numberValue(overview, key)
		if !ok || value < 0 {
			return nil, fmt.Errorf("overview missing valid %s", key)
		}
		result[key] = value
	}
	recent, ok := arrayValue(overview, "recent_lists")
	if !ok || len(recent) > 5 {
		return nil, errors.New("overview recent_lists is invalid")
	}
	return result, nil
}

func (r *runner) createList(name string) (string, error) {
	res, err := r.callJSON(http.MethodPost, "/lists", r.a, map[string]string{"name": name})
	if err != nil {
		return "", err
	}
	if err := expectStatus(res, http.StatusCreated); err != nil {
		return "", err
	}
	return resourceID(res.value, "todo_list")
}

func (r *runner) waitForHealth(timeout time.Duration) error {
	if timeout <= 0 {
		return nil
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		res, err := r.call(http.MethodGet, "/healthz", credentials{})
		if err == nil && res.status == http.StatusOK {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("timed out waiting for /healthz")
}

func (r *runner) callJSON(method, path string, auth credentials, body any) (response, error) {
	if body == nil {
		return r.call(method, path, auth)
	}
	data, err := json.Marshal(body)
	if err != nil {
		return response{}, err
	}
	return r.callWithBody(method, path, auth, data)
}

func (r *runner) call(method, path string, auth credentials) (response, error) {
	return r.callWithBody(method, path, auth, nil)
}

func (r *runner) callWithBody(method, path string, auth credentials, body []byte) (response, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.client.Timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, r.base+path, bytes.NewReader(body))
	if err != nil {
		return response{}, err
	}
	if auth.username != "" {
		request.SetBasicAuth(auth.username, auth.password)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if r.verbose {
		fmt.Fprintf(os.Stderr, ">>> %s %s\n", method, path)
	}
	resp, err := r.client.Do(request)
	if err != nil {
		return response{}, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return response{}, err
	}
	result := response{status: resp.StatusCode, body: data}
	if len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, &result.value); err != nil {
			return result, fmt.Errorf("%s %s returned invalid JSON: %w", method, path, err)
		}
	}
	return result, nil
}

func expectStatus(res response, status int) error {
	if res.status != status {
		return fmt.Errorf("expected HTTP %d, got %d (%s)", status, res.status, stringify(res.value))
	}
	return nil
}

func expectError(res response, status int) error {
	if err := expectStatus(res, status); err != nil {
		return err
	}
	return validateErrorBody(res.value)
}

func expectValidation(res response) error {
	if !isValidationStatus(res.status) {
		return fmt.Errorf("expected validation status 400 or 422, got %d", res.status)
	}
	return validateErrorBody(res.value)
}

func validateErrorBody(value any) error {
	object, ok := value.(map[string]any)
	if !ok || len(object) != 2 {
		return fmt.Errorf("error response must contain exactly code and message, got %s", stringify(value))
	}
	if code, ok := object["code"].(string); !ok || code == "" {
		return errors.New("error response has invalid code")
	}
	if message, ok := object["message"].(string); !ok || message == "" {
		return errors.New("error response has invalid message")
	}
	return nil
}

func isValidationStatus(status int) bool {
	return status == http.StatusBadRequest || status == http.StatusUnprocessableEntity
}

func objectValue(value any, key string) (map[string]any, bool) {
	object, ok := value.(map[string]any)
	if !ok {
		return nil, false
	}
	child, ok := object[key].(map[string]any)
	return child, ok
}

func arrayValue(value any, key string) ([]any, bool) {
	object, ok := value.(map[string]any)
	if !ok {
		return nil, false
	}
	items, ok := object[key].([]any)
	return items, ok
}

func stringValue(value any, key string) (string, bool) {
	object, ok := value.(map[string]any)
	if !ok {
		return "", false
	}
	result, ok := object[key].(string)
	return result, ok
}

func stringValueNested(value any, outer, inner string) (string, bool) {
	object, ok := objectValue(value, outer)
	if !ok {
		return "", false
	}
	return stringValue(object, inner)
}

func numberValue(value any, key string) (int, bool) {
	object, ok := value.(map[string]any)
	if !ok {
		return 0, false
	}
	number, ok := object[key].(float64)
	return int(number), ok && number == float64(int(number))
}

func resourceID(value any, wrapper string) (string, error) {
	id, ok := stringValueNested(value, wrapper, "id")
	if !ok || id == "" {
		return "", fmt.Errorf("response missing %s.id", wrapper)
	}
	return id, nil
}

func parseCredentials(value string) (credentials, error) {
	username, password, ok := strings.Cut(value, ":")
	if !ok || username == "" || password == "" {
		return credentials{}, errors.New("expected username:password")
	}
	return credentials{username: username, password: password}, nil
}

func normalizeURL(value string) (string, error) {
	parsed, err := url.Parse(strings.TrimRight(value, "/"))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", errors.New("expected an absolute URL")
	}
	return strings.TrimRight(parsed.String(), "/"), nil
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func runID() string {
	var data [6]byte
	if _, err := rand.Read(data[:]); err == nil {
		return base64.RawURLEncoding.EncodeToString(data[:])
	}
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}

func stringify(value any) string {
	data, _ := json.Marshal(value)
	if len(data) == 0 {
		return "<empty>"
	}
	return string(data)
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func unique(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if !contains(result, value) {
			result = append(result, value)
		}
	}
	return result
}

func sameStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "apitest: "+format+"\n", args...)
	os.Exit(2)
}
