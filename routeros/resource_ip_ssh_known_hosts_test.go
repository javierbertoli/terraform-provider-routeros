package routeros

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testIpSshKnownHosts = "routeros_ip_ssh_known_hosts.test"

func TestAccIpSshKnownHostsTest_basic(t *testing.T) {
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
				CheckDestroy:      testCheckResourceDestroy("/ip/ssh/known-hosts", "routeros_ip_ssh_known_hosts"),
				Steps: []resource.TestStep{
					{
						Config: testAccIpSshKnownHostsConfig(),
						Check: resource.ComposeTestCheckFunc(
							testResourcePrimaryInstanceId(testIpSshKnownHosts),
							resource.TestCheckResourceAttr(testIpSshKnownHosts, "key_type", "ed25519"),
						),
					},
				},
			})
		})
	}
}

func testAccIpSshKnownHostsConfig() string {
	return fmt.Sprintf(`%v
resource "routeros_ip_ssh_known_hosts" "test" {
  host = "192.0.2.10"
  key  = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEScsvZ0uMwvprck0sdKC4u1QVq9G/EbfZ88GIWUJkcH"
}
`, providerConfig)
}
