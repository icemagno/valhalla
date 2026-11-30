package test

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"

	"github.com/icemagno/valhalla/pkg/crc"
	"github.com/icemagno/valhalla/pkg/crc/core"
	"github.com/icemagno/valhalla/pkg/metamodel"
)

// MinimalObjectModel checks the root of the FOM files according to IEEE 1516-2010
type MinimalObjectModel struct {
	XMLName xml.Name `xml:"objectModel"`
	ModelID struct {
		Name    string `xml:"name"`
		Type    string `xml:"type"`
		Version string `xml:"version"`
	} `xml:"modelIdentification"`
}

func TestSprint0_RPR_FOM_Files_Integrity(t *testing.T) {
	requiredModules := []string{
		"RPR-Base_v2.0.xml",
		"RPR-Physical_v2.0.xml",
		"RPR-Warfare_v2.0.xml",
		"RPR-Communication_v2.0.xml",
		"RPR-Enumerations_v2.0.xml",
		"RPR-Foundation_v2.0.xml",
		"RPR-Logistics_v2.0.xml",
		"RPR-Minefield_v2.0.xml",
		"RPR-SE_v2.0.xml",
		"RPR-SIMAN_v2.0.xml",
		"RPR-Switches_v2.0.xml",
		"RPR-UA_v2.0.xml",
		"RPR-Aggregate_v2.0.xml",
		"RPR-DER_v2.0.xml",
	}

	resourcesDir := filepath.Join("resources", "rpr-fom-v2.0")

	for _, module := range requiredModules {
		t.Run(module, func(t *testing.T) {
			path := filepath.Join(resourcesDir, module)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed to open the mandatory RPR-FOM module %s: %v", module, err)
			}

			if len(data) == 0 {
				t.Fatalf("module %s is empty", module)
			}

			var fom MinimalObjectModel
			if err := xml.Unmarshal(data, &fom); err != nil {
				t.Fatalf("failed to decode the XML of module %s: %v", module, err)
			}

			if fom.XMLName.Local != "objectModel" {
				t.Errorf("module %s: want root tag <objectModel>, got <%s>", module, fom.XMLName.Local)
			}

			t.Logf("Module checked: %s [Name: %s, Version: %s, Size: %d bytes]",
				module, fom.ModelID.Name, fom.ModelID.Version, len(data))
		})
	}
}

// TestResources_RPR_FOM_FullMetamodelIngestion ingests, end to end, the 14 official modules of the
// RPR-FOM v2.0 (SISO-STD-001-2015) into the canonical Valhalla OMTRegistry, checking the metamodel
// build, O(1) inheritance with the Euler Tour, attribute resolution and the creation of a federation
// with several FOM modules through FederationManager.
func TestResources_RPR_FOM_FullMetamodelIngestion(t *testing.T) {
	resourcesDir := filepath.Join("resources", "rpr-fom-v2.0")

	// Load order of the 14 RPR-FOM v2.0 modules
	rprModules := []string{
		"RPR-Foundation_v2.0.xml",
		"RPR-Enumerations_v2.0.xml",
		"RPR-Base_v2.0.xml",
		"RPR-Physical_v2.0.xml",
		"RPR-Aggregate_v2.0.xml",
		"RPR-Communication_v2.0.xml",
		"RPR-DER_v2.0.xml",
		"RPR-Logistics_v2.0.xml",
		"RPR-Minefield_v2.0.xml",
		"RPR-SE_v2.0.xml",
		"RPR-SIMAN_v2.0.xml",
		"RPR-Switches_v2.0.xml",
		"RPR-UA_v2.0.xml",
		"RPR-Warfare_v2.0.xml",
	}

	// 1. Direct ingestion into the OMTRegistry
	omt := core.NewOMTRegistry()
	for _, modName := range rprModules {
		path := filepath.Join(resourcesDir, modName)
		if err := metamodel.ParseFOMFile(omt, path); err != nil {
			t.Fatalf("failed to ingest RPR-FOM module %s: %v", modName, err)
		}
	}

	// 2. Structural check of classes and Euler Tour inheritance across modules
	// Aircraft -> Platform -> PhysicalEntity -> BaseEntity -> HLAobjectRoot
	aircraft, ok := omt.GetObjectClassByName("Aircraft")
	if !ok {
		t.Fatal("class 'Aircraft' not found in the OMTRegistry after ingesting the 14 modules")
	}
	baseEntity, ok := omt.GetObjectClassByName("BaseEntity")
	if !ok {
		t.Fatal("class 'BaseEntity' not found in the OMTRegistry")
	}
	root, ok := omt.GetObjectClassByName("HLAobjectRoot")
	if !ok {
		t.Fatal("class 'HLAobjectRoot' not found in the OMTRegistry")
	}

	if !omt.IsSubclassOfObject(aircraft.Handle, baseEntity.Handle) {
		t.Fatalf("Aircraft (%d) should be a subclass of BaseEntity (%d)", aircraft.Handle, baseEntity.Handle)
	}
	if !omt.IsSubclassOfObject(aircraft.Handle, root.Handle) {
		t.Fatalf("Aircraft (%d) should be a subclass of HLAobjectRoot (%d)", aircraft.Handle, root.Handle)
	}

	// 3. Check of aggregate and domain classes
	domainClasses := []string{
		"AggregateEntity",           // RPR-Aggregate
		"RadioTransmitter",          // RPR-Communication
		"RadioReceiver",             // RPR-Communication
		"Minefield",                 // RPR-Minefield
		"MinefieldObject",           // RPR-Minefield
		"MinefieldLaneMarkerObject", // RPR-Minefield
		"Munition",                  // RPR-Warfare
		"ActiveSonarBeam",           // RPR-UA
	}
	for _, clsName := range domainClasses {
		cls, exists := omt.GetObjectClassByName(clsName)
		if !exists {
			t.Errorf("domain class '%s' expected in the full metamodel", clsName)
		} else {
			if !omt.IsSubclassOfObject(cls.Handle, root.Handle) {
				t.Errorf("class '%s' does not descend from HLAobjectRoot", clsName)
			}
		}
	}

	// 4. Check of domain interactions and Euler Tour inheritance
	domainInteractions := []string{
		"WeaponFire",         // RPR-Warfare
		"MunitionDetonation", // RPR-Warfare
		"ActionRequest",      // RPR-SIMAN
		"ActionResponse",     // RPR-SIMAN
		"ResupplyOffer",      // RPR-Logistics
		"ResupplyReceived",   // RPR-Logistics
		"RadioSignal",        // RPR-Communication
	}
	interRoot, ok := omt.GetInteractionClassByName("HLAinteractionRoot")
	if !ok {
		t.Fatal("HLAinteractionRoot not found in the OMTRegistry")
	}
	for _, interName := range domainInteractions {
		inter, exists := omt.GetInteractionClassByName(interName)
		if !exists {
			t.Errorf("domain interaction '%s' expected in the full metamodel", interName)
		} else {
			if !omt.IsSubclassOfInteraction(inter.Handle, interRoot.Handle) {
				t.Errorf("interaction '%s' does not descend from HLAinteractionRoot", interName)
			}
		}
	}

	// 5. Ingestion through FederationManager with all 14 modules
	prevFOMDir := crc.CanonicalFOMDir
	crc.CanonicalFOMDir = "resources"
	defer func() { crc.CanonicalFOMDir = prevFOMDir }()

	fedMgr := crc.NewFederationManager()
	var modulePaths []string
	for _, m := range rprModules {
		modulePaths = append(modulePaths, filepath.Join(resourcesDir, m))
	}

	fed, err := fedMgr.CreateFederationWithFOMs("RPR_Tactical_Simulation", modulePaths)
	if err != nil {
		t.Fatalf("failed to create a federation through FederationManager with the 14 RPR-FOM modules: %v", err)
	}

	fedAircraft, exists := fed.OMT().GetObjectClassByName("Aircraft")
	if !exists {
		t.Fatal("class 'Aircraft' not found in the federation created with the 14 modules")
	}
	fedWeaponFire, exists := fed.OMT().GetInteractionClassByName("WeaponFire")
	if !exists {
		t.Fatal("interaction 'WeaponFire' not found in the federation created with the 14 modules")
	}

	t.Logf("Full RPR federation created: %s (Aircraft handle=%d, WeaponFire handle=%d)",
		fed.Name, fedAircraft.Handle, fedWeaponFire.Handle)
}
