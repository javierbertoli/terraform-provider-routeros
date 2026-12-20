#The ID can be found via API or the terminal
#The command for the terminal is -> :put [/interface/xfrm get [print show-ids]]
terraform import routeros_interface_xfrm.test "*F"
#Or you can import a resource using one of its attributes
terraform import routeros_interface_xfrm.test "name=xfrm1"
