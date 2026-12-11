package feishu

import (
	"context"
	"slices"
	"testing"

	"github.com/chyroc/lark"
)

func TestGetLeaveUserIdsFollowsPagination(t *testing.T) {
	client := lark.New()
	client.Mock().MockEHRGetEHREmployeeList(func(_ context.Context, req *lark.GetEHREmployeeListReq, _ ...lark.MethodOptionFunc) (*lark.GetEHREmployeeListResp, *lark.Response, error) {
		if !slices.Equal(req.Status, []int64{5}) || req.UserIDType == nil || *req.UserIDType != lark.IDTypeUnionID {
			t.Fatalf("expected departed employees identified by union ID, got %+v", req)
		}
		if req.PageToken == nil {
			return &lark.GetEHREmployeeListResp{
				Items:     []*lark.GetEHREmployeeListRespItem{{UserID: "first"}},
				PageToken: "next",
				HasMore:   true,
			}, nil, nil
		}
		if *req.PageToken != "next" {
			t.Fatalf("page token = %q, want next", *req.PageToken)
		}
		return &lark.GetEHREmployeeListResp{
			Items: []*lark.GetEHREmployeeListRespItem{{UserID: "second"}},
		}, nil, nil
	})

	ids, err := getLeaveUserIds(client)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"first", "second"}; !slices.Equal(ids, want) {
		t.Fatalf("getLeaveUserIds() = %v, want %v", ids, want)
	}
}
