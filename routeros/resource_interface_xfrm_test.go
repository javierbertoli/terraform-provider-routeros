package routeros

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testInterfaceXfrm = "routeros_interface_xfrm.test"

func TestAccInterfaceXfrmTest_basic(t *testing.T) {
	if !testCheckMinVersion(t, "7.25") {
		t.Logf("Test skipped, the minimum required version is 7.25")
		return
	}

	t.Parallel()
	for _, name := range testNames {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck: func() {
					testAccPreCheck(t)
					testSetTransportEnv(t, name)
				},
				ProviderFactories: testAccProviderFactories,
				CheckDestroy:      testCheckResourceDestroy("/interface/xfrm", "routeros_interface_xfrm"),
				Steps: []resource.TestStep{
					{
						Config: testAccInterfaceXfrmConfig(),
						Check: resource.ComposeTestCheckFunc(
							testResourcePrimaryInstanceId(testInterfaceXfrm),
							resource.TestCheckResourceAttr(testInterfaceXfrm, "mtu", "1400"),
						),
					},
				},
			})
		})
	}
}

func testAccInterfaceXfrmConfig() string {
	return fmt.Sprintf(`%v
resource "routeros_interface_xfrm" "test" {
  name = "test-xfrm"
  mtu  = "1400"
}
`, providerConfig)
}
