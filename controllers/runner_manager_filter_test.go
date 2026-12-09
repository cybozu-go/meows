package controllers

import (
	"slices"
	"testing"

	"github.com/cybozu-go/meows/github"
	"github.com/cybozu-go/meows/runner"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestResultMatches(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		results []string
		result  string
		want    bool
	}{
		{
			name:    "empty filter notifies success",
			results: nil,
			result:  runner.JobResultSuccess,
			want:    true,
		},
		{
			name:    "empty filter notifies failure",
			results: []string{},
			result:  runner.JobResultFailure,
			want:    true,
		},
		{
			name:    "failure-only filter drops success",
			results: []string{runner.JobResultFailure},
			result:  runner.JobResultSuccess,
			want:    false,
		},
		{
			name:    "failure-only filter allows failure",
			results: []string{runner.JobResultFailure},
			result:  runner.JobResultFailure,
			want:    true,
		},
		{
			name:    "multi filter allows listed",
			results: []string{runner.JobResultFailure, runner.JobResultCancelled},
			result:  runner.JobResultCancelled,
			want:    true,
		},
		{
			name:    "multi filter drops unlisted",
			results: []string{runner.JobResultFailure, runner.JobResultCancelled},
			result:  runner.JobResultUnknown,
			want:    false,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := resultMatches(makeResultSet(tc.results), tc.result)
			if got != tc.want {
				t.Errorf("resultMatches(makeResultSet(%v), %q) = %v; want %v", tc.results, tc.result, got, tc.want)
			}
		})
	}
}

func TestFilterOwnRunners(t *testing.T) {
	t.Parallel()

	runners := []*github.Runner{
		{Name: "labeled", ID: 1, Labels: []string{"ns/pool", "meows-cluster.a"}},
		{Name: "labeled-with-pod", ID: 2, Labels: []string{"ns/pool", "meows-cluster.a"}},
		{Name: "unlabeled-with-pod", ID: 3, Labels: []string{"ns/pool"}},
		{Name: "unlabeled", ID: 4, Labels: []string{"ns/pool"}},
		{Name: "other-cluster", ID: 5, Labels: []string{"ns/pool", "meows-cluster.b"}},
		{Name: "similar-cluster", ID: 6, Labels: []string{"ns/pool", "meows-cluster.aa"}},
	}
	podList := &corev1.PodList{
		Items: []corev1.Pod{
			{ObjectMeta: metav1.ObjectMeta{Name: "labeled-with-pod"}},
			{ObjectMeta: metav1.ObjectMeta{Name: "unlabeled-with-pod"}},
		},
	}

	tests := []struct {
		name        string
		clusterName string
		podList     *corev1.PodList
		want        []string
	}{
		{
			name:        "without cluster name, runners without a cluster label are its own",
			clusterName: "",
			podList:     podList,
			want:        []string{"unlabeled-with-pod", "unlabeled"},
		},
		{
			name:        "with cluster name, runners with the cluster label and unlabeled runners with a pod are its own",
			clusterName: "a",
			podList:     podList,
			want:        []string{"labeled", "labeled-with-pod", "unlabeled-with-pod"},
		},
		{
			name:        "with cluster name and no pods, only runners with the cluster label are its own",
			clusterName: "a",
			podList:     &corev1.PodList{},
			want:        []string{"labeled", "labeled-with-pod"},
		},
		{
			name:        "a pod does not make a runner of another cluster its own",
			clusterName: "b",
			podList:     podList,
			want:        []string{"unlabeled-with-pod", "other-cluster"},
		},
		{
			name:        "another cluster does not take runners of the first cluster",
			clusterName: "b",
			podList:     &corev1.PodList{},
			want:        []string{"other-cluster"},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, r := range filterOwnRunners(runners, tc.podList, tc.clusterName) {
				got = append(got, r.Name)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("filterOwnRunners(clusterName=%q) = %v; want %v", tc.clusterName, got, tc.want)
			}
		})
	}
}
