package routeros

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testIpIpsecKey = "routeros_ip_ipsec_key.test"

func TestAccIpIpsecKeyTest_basic(t *testing.T) {
	// RouterOS 7.22 removed the generate-key command this resource depends on,
	// and 7.24 removed the /ip/ipsec/key menu entirely.
	if !testCheckMaxVersion(t, "7.21") {
		t.Logf("Test skipped, the maximum supported version is 7.21")
		return
	}

	// t.Parallel()
	for _, name := range testNames {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck: func() {
					testAccPreCheck(t)
					testSetTransportEnv(t, name)
				},
				ProviderFactories: testAccProviderFactories,
				CheckDestroy:      testCheckResourceDestroy("/ip/ipsec/key", "routeros_ip_ipsec_key"),
				Steps: []resource.TestStep{
					{
						Config: testAccIpIpsecKeyConfig(),
						Check: resource.ComposeTestCheckFunc(
							testResourcePrimaryInstanceId(testIpIpsecKey),
							resource.TestCheckResourceAttr(testIpIpsecKey, "name", "test-key"),
							resource.TestCheckResourceAttr(testIpIpsecKey, "key_size", "2048"),
						),
					},
				},
			})
		})
	}
}

func testAccIpIpsecKeyConfig() string {
	return fmt.Sprintf(`%v

resource "routeros_ip_ipsec_key" "test" {
  name     = "test-key"
  key_size = 2048
}
`, providerConfig)
}
