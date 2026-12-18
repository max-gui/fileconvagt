package filesets

import (
	"context"
	"flag"

	"github.com/max-gui/logagent/pkg/confload"
	"github.com/max-gui/logagent/pkg/logagent"
)

var (
	Nexusurl, Nexususr, Nexuspass *string
	NexusRoUsr, NexusRoPass       string
	// Cacheminutes                   *int
)

func StartupInit(nexusurl, nexususr, nexuspass, rousr, ropass string) {

	*Nexusurl = nexusurl
	*Nexususr = nexususr
	*Nexuspass = nexuspass
	NexusRoUsr = rousr
	NexusRoPass = ropass
	// confmap := map[string]interface{}{}
	// yaml.Unmarshal(bytes, confmap)
	// *Acltoken = acltoken // confmap["af-arch"].(map[interface{}]interface{})["resource"].(map[interface{}]interface{})["private"].(map[interface{}]interface{})["acl-token"].(string)
}

func StartupInitWithConfMap(confmap map[string]interface{}, c context.Context) {
	nexusConf := confload.GetConfDetail("nexus", confmap, c)
	nexus_ro_Conf := confload.GetConfDetail("nexus_ro", confmap, c)
	if nexusConf != nil && nexus_ro_Conf != nil {
		nexusconfMap := nexusConf.(map[string]interface{})
		nexusurl := nexusconfMap["url"].(string)
		nexususr := nexusconfMap["username"].(string)
		nexuspass := nexusconfMap["password"].(string)

		nexusROconfMap := nexus_ro_Conf.(map[string]interface{})
		nexusROusr := nexusROconfMap["username"].(string)
		nexusROpass := nexusROconfMap["password"].(string)
		StartupInit(nexusurl, nexususr, nexuspass, nexusROusr, nexusROpass)
	} else {
		logger := logagent.RecreateWith(c)
		logger.Panicf("nexus or nexus_ro configuration is missing")
	}
}

func init() {
	// Appname = "charon"
	Nexusurl = flag.String("nexus url", "", "nexus url")
	Nexususr = flag.String("nexus user", "", "nexus user")
	Nexuspass = flag.String("nexus pass", "", "nexus pass")
}

// var Reppath = func() string {
// 	return *Apppath + PthSep + *Repopathname + PthSep
// }
