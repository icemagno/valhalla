package core

import (
	"testing"
)

func TestOMTRegistry_StandardMIM(t *testing.T) {
	reg := NewOMTRegistry()

	// 1. Check HLAobjectRoot
	objRoot, exists := reg.GetObjectClass(HLAobjectRootHandle)
	if !exists {
		t.Fatalf("HLAobjectRoot was not initialized in the default MIM")
	}
	if objRoot.Name != HLAobjectRootName {
		t.Fatalf("invalid name for HLAobjectRoot: %s", objRoot.Name)
	}

	// 2. Check HLAprivilegeToDeleteObject
	privAttr, err := reg.ResolveAttribute(HLAobjectRootHandle, HLAprivilegeToDeleteObjectHandle)
	if err != nil {
		t.Fatalf("failed to resolve HLAprivilegeToDeleteObject: %v", err)
	}
	if privAttr.Name != HLAprivilegeToDeleteObjectName {
		t.Fatalf("unexpected attribute name: %s", privAttr.Name)
	}

	// 3. Check HLAinteractionRoot
	intRoot, exists := reg.GetInteractionClass(HLAinteractionRootHandle)
	if !exists {
		t.Fatalf("HLAinteractionRoot was not initialized in the default MIM")
	}
	if intRoot.Name != HLAinteractionRootName {
		t.Fatalf("invalid name for HLAinteractionRoot: %s", intRoot.Name)
	}
}

func TestOMTRegistry_HierarchyAndEulerIntervals(t *testing.T) {
	reg := NewOMTRegistry()

	// Build the hierarchy:
	// HLAobjectRoot (1)
	//   -> BaseEntity (2)
	//        -> Platform (3)
	//             -> Aircraft (4)
	//                  -> FighterJet (5)
	//   -> CulturalFeature (6)

	baseEntity, err := reg.AddObjectClass("BaseEntity", HLAobjectRootHandle)
	if err != nil {
		t.Fatalf("failed to create BaseEntity: %v", err)
	}
	platform, err := reg.AddObjectClass("Platform", baseEntity.Handle)
	if err != nil {
		t.Fatalf("failed to create Platform: %v", err)
	}
	aircraft, err := reg.AddObjectClass("Aircraft", platform.Handle)
	if err != nil {
		t.Fatalf("failed to create Aircraft: %v", err)
	}
	fighterJet, err := reg.AddObjectClass("FighterJet", aircraft.Handle)
	if err != nil {
		t.Fatalf("failed to create FighterJet: %v", err)
	}
	cultural, err := reg.AddObjectClass("CulturalFeature", HLAobjectRootHandle)
	if err != nil {
		t.Fatalf("failed to create CulturalFeature: %v", err)
	}

	// Add attributes at different levels
	attrPos, err := reg.AddAttribute(baseEntity.Handle, "Position", "Spatial")
	if err != nil {
		t.Fatalf("failed to create Position: %v", err)
	}
	attrAlt, err := reg.AddAttribute(aircraft.Handle, "Altitude", "Float32")
	if err != nil {
		t.Fatalf("failed to create Altitude: %v", err)
	}
	attrBay, err := reg.AddAttribute(fighterJet.Handle, "WeaponBayOpen", "Boolean")
	if err != nil {
		t.Fatalf("failed to create WeaponBayOpen: %v", err)
	}

	// Test the resolution of inherited attributes
	resolvedPos, err := reg.ResolveAttribute(fighterJet.Handle, attrPos.Handle)
	if err != nil || resolvedPos.Name != "Position" {
		t.Fatalf("FighterJet failed to inherit Position from BaseEntity: %v", err)
	}

	resolvedAlt, err := reg.ResolveAttribute(fighterJet.Handle, attrAlt.Handle)
	if err != nil || resolvedAlt.Name != "Altitude" {
		t.Fatalf("FighterJet failed to inherit Altitude from Aircraft: %v", err)
	}

	resolvedBay, err := reg.ResolveAttribute(fighterJet.Handle, attrBay.Handle)
	if err != nil || resolvedBay.Name != "WeaponBayOpen" {
		t.Fatalf("FighterJet failed to resolve its own attribute WeaponBayOpen: %v", err)
	}

	// The attribute of FighterJet must NOT exist in BaseEntity
	if _, err := reg.ResolveAttribute(baseEntity.Handle, attrBay.Handle); err == nil {
		t.Fatalf("BaseEntity wrongly resolved WeaponBayOpen")
	}

	// Test Subclass O(1) through Euler Tour interval encoding
	if !reg.IsSubclassOfObject(fighterJet.Handle, aircraft.Handle) {
		t.Fatalf("FighterJet must be a subclass of Aircraft")
	}
	if !reg.IsSubclassOfObject(fighterJet.Handle, platform.Handle) {
		t.Fatalf("FighterJet must be a subclass of Platform")
	}
	if !reg.IsSubclassOfObject(fighterJet.Handle, baseEntity.Handle) {
		t.Fatalf("FighterJet must be a subclass of BaseEntity")
	}
	if !reg.IsSubclassOfObject(fighterJet.Handle, HLAobjectRootHandle) {
		t.Fatalf("FighterJet must be a subclass of HLAobjectRoot")
	}

	// FighterJet is NOT a subclass of CulturalFeature
	if reg.IsSubclassOfObject(fighterJet.Handle, cultural.Handle) {
		t.Fatalf("FighterJet must NOT be a subclass of CulturalFeature")
	}
	// Platform is NOT a subclass of FighterJet
	if reg.IsSubclassOfObject(platform.Handle, fighterJet.Handle) {
		t.Fatalf("Platform must NOT be a subclass of FighterJet")
	}
}

func BenchmarkOMTRegistry_IsSubclassOfObject(b *testing.B) {
	reg := NewOMTRegistry()
	c1, _ := reg.AddObjectClass("C1", HLAobjectRootHandle)
	c2, _ := reg.AddObjectClass("C2", c1.Handle)
	c3, _ := reg.AddObjectClass("C3", c2.Handle)
	c4, _ := reg.AddObjectClass("C4", c3.Handle)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = reg.IsSubclassOfObject(c4.Handle, c1.Handle)
	}
}

func BenchmarkOMTRegistry_ResolveAttribute(b *testing.B) {
	reg := NewOMTRegistry()
	c1, _ := reg.AddObjectClass("C1", HLAobjectRootHandle)
	attr, _ := reg.AddAttribute(c1.Handle, "Pos", "Spatial")
	c2, _ := reg.AddObjectClass("C2", c1.Handle)
	c3, _ := reg.AddObjectClass("C3", c2.Handle)
	c4, _ := reg.AddObjectClass("C4", c3.Handle)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = reg.ResolveAttribute(c4.Handle, attr.Handle)
	}
}

func TestOMTRegistry_ClassNamingCollision_DifferentBranches(t *testing.T) {
	reg := NewOMTRegistry()

	branchA, err := reg.AddObjectClass("BranchA", HLAobjectRootHandle)
	if err != nil {
		t.Fatalf("failed to create BranchA: %v", err)
	}
	branchB, err := reg.AddObjectClass("BranchB", HLAobjectRootHandle)
	if err != nil {
		t.Fatalf("failed to create BranchB: %v", err)
	}

	// 1. Create a class with the same simple name "Sensor" under different branches
	sensorA, err := reg.AddObjectClass("Sensor", branchA.Handle)
	if err != nil {
		t.Fatalf("failed to create Sensor under BranchA: %v", err)
	}
	sensorB, err := reg.AddObjectClass("Sensor", branchB.Handle)
	if err != nil {
		t.Fatalf("failed to create Sensor under BranchB (undue collision): %v", err)
	}

	if sensorA.Handle == sensorB.Handle {
		t.Fatalf("SensorA and SensorB must have distinct handles; got: %d and %d", sensorA.Handle, sensorB.Handle)
	}
	if sensorA.QualifiedName != "HLAobjectRoot.BranchA.Sensor" {
		t.Fatalf("unexpected FQCN for SensorA: %s", sensorA.QualifiedName)
	}
	if sensorB.QualifiedName != "HLAobjectRoot.BranchB.Sensor" {
		t.Fatalf("unexpected FQCN for SensorB: %s", sensorB.QualifiedName)
	}

	// 2. Isolated attributes
	attrA, err := reg.AddAttribute(sensorA.Handle, "Range", "HLAfloat32BE")
	if err != nil {
		t.Fatalf("failed to add Range to SensorA: %v", err)
	}
	attrB, err := reg.AddAttribute(sensorB.Handle, "Temperature", "HLAfloat32BE")
	if err != nil {
		t.Fatalf("failed to add Temperature to SensorB: %v", err)
	}

	if _, err := reg.ResolveAttribute(sensorA.Handle, attrA.Handle); err != nil {
		t.Fatalf("Range must exist in SensorA: %v", err)
	}
	if _, err := reg.ResolveAttribute(sensorA.Handle, attrB.Handle); err == nil {
		t.Fatalf("Temperature must NOT exist in SensorA")
	}
	if _, err := reg.ResolveAttribute(sensorB.Handle, attrB.Handle); err != nil {
		t.Fatalf("Temperature must exist in SensorB: %v", err)
	}
	if _, err := reg.ResolveAttribute(sensorB.Handle, attrA.Handle); err == nil {
		t.Fatalf("Range must NOT exist in SensorB")
	}

	// 3. Euler Tour subclasses
	if !reg.IsSubclassOfObject(sensorA.Handle, branchA.Handle) {
		t.Fatalf("SensorA must be a subclass of BranchA")
	}
	if reg.IsSubclassOfObject(sensorA.Handle, branchB.Handle) {
		t.Fatalf("SensorA must NOT be a subclass of BranchB")
	}
	if !reg.IsSubclassOfObject(sensorB.Handle, branchB.Handle) {
		t.Fatalf("SensorB must be a subclass of BranchB")
	}
	if reg.IsSubclassOfObject(sensorB.Handle, branchA.Handle) {
		t.Fatalf("SensorB must NOT be a subclass of BranchA")
	}

	// 4. Resolution by canonical FQCN
	cls1, ok1 := reg.GetObjectClassByName("HLAobjectRoot.BranchA.Sensor")
	if !ok1 || cls1.Handle != sensorA.Handle {
		t.Fatalf("failed to resolve by the full FQCN BranchA.Sensor")
	}
	cls2, ok2 := reg.GetObjectClassByName("HLAobjectRoot.BranchB.Sensor")
	if !ok2 || cls2.Handle != sensorB.Handle {
		t.Fatalf("failed to resolve by the full FQCN BranchB.Sensor")
	}

	// 5. Resolution by qualified suffix without HLAobjectRoot
	clsRel1, okRel1 := reg.GetObjectClassByName("BranchA.Sensor")
	if !okRel1 || clsRel1.Handle != sensorA.Handle {
		t.Fatalf("failed to resolve by the relative qualified name BranchA.Sensor")
	}
	clsRel2, okRel2 := reg.GetObjectClassByName("BranchB.Sensor")
	if !okRel2 || clsRel2.Handle != sensorB.Handle {
		t.Fatalf("failed to resolve by the relative qualified name BranchB.Sensor")
	}

	// 6. Resolution by an ambiguous simple name MUST fail
	if _, okAmb := reg.GetObjectClassByName("Sensor"); okAmb {
		t.Fatalf("GetObjectClassByName('Sensor') should fail by ambiguity")
	}
	if _, errAmb := reg.ResolveObjectClass("Sensor"); errAmb != ErrAmbiguousClass {
		t.Fatalf("ResolveObjectClass('Sensor') expected ErrAmbiguousClass, got: %v", errAmb)
	}

	// 7. Resolution by an unambiguous simple name MUST succeed
	clsBranchA, okBranchA := reg.GetObjectClassByName("BranchA")
	if !okBranchA || clsBranchA.Handle != branchA.Handle {
		t.Fatalf("GetObjectClassByName('BranchA') should resolve to a single class")
	}
}

func TestOMTRegistry_InteractionNamingCollision_DifferentBranches(t *testing.T) {
	reg := NewOMTRegistry()

	sysA, err := reg.AddInteractionClass("SystemA", HLAinteractionRootHandle)
	if err != nil {
		t.Fatalf("failed to create SystemA: %v", err)
	}
	sysB, err := reg.AddInteractionClass("SystemB", HLAinteractionRootHandle)
	if err != nil {
		t.Fatalf("failed to create SystemB: %v", err)
	}

	// Create an interaction with the same simple name "Ping" under different branches
	pingA, err := reg.AddInteractionClass("Ping", sysA.Handle)
	if err != nil {
		t.Fatalf("failed to create Ping under SystemA: %v", err)
	}
	pingB, err := reg.AddInteractionClass("Ping", sysB.Handle)
	if err != nil {
		t.Fatalf("failed to create Ping under SystemB (undue collision): %v", err)
	}

	if pingA.Handle == pingB.Handle {
		t.Fatalf("PingA and PingB must have distinct handles; got: %d and %d", pingA.Handle, pingB.Handle)
	}
	if pingA.QualifiedName != "HLAinteractionRoot.SystemA.Ping" {
		t.Fatalf("unexpected FQCN for PingA: %s", pingA.QualifiedName)
	}
	if pingB.QualifiedName != "HLAinteractionRoot.SystemB.Ping" {
		t.Fatalf("unexpected FQCN for PingB: %s", pingB.QualifiedName)
	}

	// FQCN resolution
	p1, ok1 := reg.GetInteractionClassByName("HLAinteractionRoot.SystemA.Ping")
	if !ok1 || p1.Handle != pingA.Handle {
		t.Fatalf("failed to resolve HLAinteractionRoot.SystemA.Ping")
	}
	p2, ok2 := reg.GetInteractionClassByName("SystemB.Ping")
	if !ok2 || p2.Handle != pingB.Handle {
		t.Fatalf("failed to resolve SystemB.Ping")
	}

	// Ambiguity
	if _, okAmb := reg.GetInteractionClassByName("Ping"); okAmb {
		t.Fatalf("GetInteractionClassByName('Ping') should fail by ambiguity")
	}
	if _, errAmb := reg.ResolveInteractionClass("Ping"); errAmb != ErrAmbiguousInteraction {
		t.Fatalf("ResolveInteractionClass('Ping') expected ErrAmbiguousInteraction, got: %v", errAmb)
	}
}

func TestOMTRegistry_TrueDuplicate_SameParent(t *testing.T) {
	reg := NewOMTRegistry()

	branch, err := reg.AddObjectClass("Branch", HLAobjectRootHandle)
	if err != nil {
		t.Fatalf("failed to create Branch: %v", err)
	}

	_, err = reg.AddObjectClass("Sensor", branch.Handle)
	if err != nil {
		t.Fatalf("first creation of Sensor failed: %v", err)
	}

	// A second attempt to create Sensor under the SAME parent MUST fail with ErrDuplicateClass
	_, err = reg.AddObjectClass("Sensor", branch.Handle)
	if err != ErrDuplicateClass {
		t.Fatalf("expected ErrDuplicateClass for a duplicate under the same parent, got: %v", err)
	}

	sys, err := reg.AddInteractionClass("System", HLAinteractionRootHandle)
	if err != nil {
		t.Fatalf("failed to create System: %v", err)
	}

	_, err = reg.AddInteractionClass("Ping", sys.Handle)
	if err != nil {
		t.Fatalf("first creation of Ping failed: %v", err)
	}

	_, err = reg.AddInteractionClass("Ping", sys.Handle)
	if err != ErrDuplicateInteraction {
		t.Fatalf("expected ErrDuplicateInteraction for a duplicate under the same parent, got: %v", err)
	}
}
