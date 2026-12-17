package bulma_test

import (
	"testing"

	_ "github.com/the-maldridge/webapp-bulma"
	"github.com/the-maldridge/webapp/adminui/adminuitest"
)

// overrides/adminui holds copies of the framework's access control pages, and
// this is what says they still carry everything the originals do.
func TestAdminUIOverrides(t *testing.T) {
	adminuitest.Check(t, "bulma")
}
