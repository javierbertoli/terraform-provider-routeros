package routeros

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

/*
  {".id": "*F", "disabled": "false", "mtu": "1400", "name": "xfrm1", "running": "false"}
*/

// https://help.mikrotik.com/docs/spaces/ROS/pages/11993097/IPsec
func ResourceInterfaceXfrm() *schema.Resource {
	resSchema := map[string]*schema.Schema{
		MetaResourcePath: PropResourcePath("/interface/xfrm"),
		MetaId:           PropId(Id),

		KeyComment:  PropCommentRw,
		KeyDisabled: PropDisabledRw,
		KeyMtu:      PropMtuRw(),
		KeyName:     PropName("Interface name."),
		KeyRunning:  PropRunningRo,
	}

	return &schema.Resource{
		Description:   "XFRM interfaces for route-based IPsec, assigned with the `interface` attribute of `routeros_ip_ipsec_policy_group`. Available in RouterOS starting from version 7.25.",
		CreateContext: DefaultCreate(resSchema),
		ReadContext:   DefaultRead(resSchema),
		UpdateContext: DefaultUpdate(resSchema),
		DeleteContext: DefaultDelete(resSchema),

		Importer: &schema.ResourceImporter{
			StateContext: ImportStateCustomContext(resSchema),
		},

		Schema: resSchema,
	}
}
