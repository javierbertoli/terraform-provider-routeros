package routeros

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

/*
  {".id": "*1", "fingerprint": "SHA256:...", "host": "10.1.2.3", "key": "ssh-ed25519 AAAA...",
   "key-type": "ed25519"}
*/

// https://help.mikrotik.com/docs/spaces/ROS/pages/132350014/SSH
func ResourceIpSSHKnownHosts() *schema.Resource {
	resSchema := map[string]*schema.Schema{
		MetaResourcePath: PropResourcePath("/ip/ssh/known-hosts"),
		MetaId:           PropId(Id),

		KeyComment: PropCommentRw,
		"fingerprint": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Host key fingerprint.",
		},
		"host": {
			Type:        schema.TypeString,
			Required:    true,
			Description: "IP address of the remote host.",
		},
		"key": {
			Type:        schema.TypeString,
			Required:    true,
			Description: "Public key of the remote host in the OpenSSH format.",
		},
		"key_type": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Host key type.",
		},
	}

	return &schema.Resource{
		Description:   "Host keys trusted by the RouterOS SSH client. Available in RouterOS starting from version 7.25.",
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
