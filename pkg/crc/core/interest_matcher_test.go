package core

import (
	"reflect"
	"sort"
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

func TestInterestMatcher_PolymorphicObjectSubscriptions(t *testing.T) {
	reg := NewOMTRegistry()

	// Hierarchy: HLAobjectRoot -> BaseEntity -> Platform -> Aircraft -> FighterJet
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

	// Attributes
	posAttr, _ := reg.AddAttribute(baseEntity.Handle, "Position", "Spatial")
	altAttr, _ := reg.AddAttribute(aircraft.Handle, "Altitude", "Float32")

	router := NewInterestMatcher(reg)

	// Fed 1 subscribes to Position in the abstract class BaseEntity
	err = router.SubscribeObjectClass(1, baseEntity.Handle, []common.AttributeHandle{posAttr.Handle}, true)
	if err != nil {
		t.Fatalf("failed to subscribe to BaseEntity.Position: %v", err)
	}

	// Fed 2 subscribes to Altitude in the class Aircraft
	err = router.SubscribeObjectClass(2, aircraft.Handle, []common.AttributeHandle{altAttr.Handle}, true)
	if err != nil {
		t.Fatalf("failed to subscribe to Aircraft.Altitude: %v", err)
	}

	// Fed 3 subscribes to Position in the leaf class FighterJet
	err = router.SubscribeObjectClass(3, fighterJet.Handle, []common.AttributeHandle{posAttr.Handle}, true)
	if err != nil {
		t.Fatalf("failed to subscribe to FighterJet.Position: %v", err)
	}

	// 1. Subscribers of Position in FighterJet -> must return Fed 1 (ancestor) and Fed 3 (direct)
	posSubs := router.GetAttributeSubscribers(fighterJet.Handle, posAttr.Handle)
	sort.Slice(posSubs, func(i, j int) bool { return posSubs[i] < posSubs[j] })
	expectedPos := []common.FederateHandle{1, 3}
	if !reflect.DeepEqual(posSubs, expectedPos) {
		t.Fatalf("wrong subscribers of FighterJet.Position: expected %v, got %v", expectedPos, posSubs)
	}

	// 2. Subscribers of Altitude in FighterJet -> must return Fed 2 (ancestor Aircraft)
	altSubs := router.GetAttributeSubscribers(fighterJet.Handle, altAttr.Handle)
	expectedAlt := []common.FederateHandle{2}
	if !reflect.DeepEqual(altSubs, expectedAlt) {
		t.Fatalf("wrong subscribers of FighterJet.Altitude: expected %v, got %v", expectedAlt, altSubs)
	}

	// 3. Subscribers of Altitude in BaseEntity -> none (only Aircraft and its subclasses)
	baseAltSubs := router.GetAttributeSubscribers(baseEntity.Handle, altAttr.Handle)
	if len(baseAltSubs) != 0 {
		t.Fatalf("BaseEntity should have no subscribers of Altitude, got %v", baseAltSubs)
	}

	// 4. Test unsubscription (Unsubscribe)
	err = router.UnsubscribeObjectClass(1, baseEntity.Handle)
	if err != nil {
		t.Fatalf("Unsubscribe failed: %v", err)
	}
	posSubsAfter := router.GetAttributeSubscribers(fighterJet.Handle, posAttr.Handle)
	expectedAfter := []common.FederateHandle{3}
	if !reflect.DeepEqual(posSubsAfter, expectedAfter) {
		t.Fatalf("after Unsubscribe of Fed 1, expected %v, got %v", expectedAfter, posSubsAfter)
	}
}

func TestInterestMatcher_PolymorphicInteractions(t *testing.T) {
	reg := NewOMTRegistry()

	// Hierarchy: HLAinteractionRoot -> WeaponFire -> MissileLaunch
	//                                -> Collision
	weaponFire, err := reg.AddInteractionClass("WeaponFire", HLAinteractionRootHandle)
	if err != nil {
		t.Fatalf("failed to create WeaponFire: %v", err)
	}
	missileLaunch, err := reg.AddInteractionClass("MissileLaunch", weaponFire.Handle)
	if err != nil {
		t.Fatalf("failed to create MissileLaunch: %v", err)
	}
	collision, err := reg.AddInteractionClass("Collision", HLAinteractionRootHandle)
	if err != nil {
		t.Fatalf("failed to create Collision: %v", err)
	}

	router := NewInterestMatcher(reg)

	// Fed 10 subscribes to the global root HLAinteractionRoot (must receive everything)
	router.SubscribeInteractionClass(10, HLAinteractionRootHandle, true)

	// Fed 20 subscribes to WeaponFire
	router.SubscribeInteractionClass(20, weaponFire.Handle, true)

	// Fed 30 subscribes only to MissileLaunch
	router.SubscribeInteractionClass(30, missileLaunch.Handle, true)

	// Fed 40 subscribes to Collision
	router.SubscribeInteractionClass(40, collision.Handle, true)

	// MissileLaunch sent -> recipients: Fed 10, Fed 20, Fed 30 (Fed 40 does NOT receive it)
	recipients := router.GetInteractionSubscribers(missileLaunch.Handle)
	sort.Slice(recipients, func(i, j int) bool { return recipients[i] < recipients[j] })
	expected := []common.FederateHandle{10, 20, 30}
	if !reflect.DeepEqual(recipients, expected) {
		t.Fatalf("wrong recipients of MissileLaunch: expected %v, got %v", expected, recipients)
	}

	// Collision sent -> recipients: Fed 10, Fed 40
	colRecipients := router.GetInteractionSubscribers(collision.Handle)
	sort.Slice(colRecipients, func(i, j int) bool { return colRecipients[i] < colRecipients[j] })
	expectedCol := []common.FederateHandle{10, 40}
	if !reflect.DeepEqual(colRecipients, expectedCol) {
		t.Fatalf("wrong recipients of Collision: expected %v, got %v", expectedCol, colRecipients)
	}

	// Test RemoveFederate (resign of Fed 10)
	router.RemoveFederate(10)
	afterResign := router.GetInteractionSubscribers(missileLaunch.Handle)
	sort.Slice(afterResign, func(i, j int) bool { return afterResign[i] < afterResign[j] })
	expectedAfter := []common.FederateHandle{20, 30}
	if !reflect.DeepEqual(afterResign, expectedAfter) {
		t.Fatalf("after the resign of Fed 10, expected %v, got %v", expectedAfter, afterResign)
	}
}

func TestInterestMatcher_NegativeCases(t *testing.T) {
	reg := NewOMTRegistry()
	router := NewInterestMatcher(reg)

	// Nonexistent class
	err := router.PublishObjectClass(1, 9999, []common.AttributeHandle{1})
	if err != ErrClassNotFound {
		t.Fatalf("expected ErrClassNotFound, got %v", err)
	}

	// Attribute that does not exist in the hierarchy
	err = router.PublishObjectClass(1, HLAobjectRootHandle, []common.AttributeHandle{9999})
	if err != ErrAttributeNotFound {
		t.Fatalf("expected ErrAttributeNotFound, got %v", err)
	}

	// Nonexistent interaction
	err = router.SubscribeInteractionClass(1, 9999, true)
	if err != ErrInteractionNotFound {
		t.Fatalf("expected ErrInteractionNotFound, got %v", err)
	}
}

func BenchmarkInterestMatcher_GetAttributeSubscribers(b *testing.B) {
	reg := NewOMTRegistry()
	base, _ := reg.AddObjectClass("Base", HLAobjectRootHandle)
	mid, _ := reg.AddObjectClass("Mid", base.Handle)
	leaf, _ := reg.AddObjectClass("Leaf", mid.Handle)

	attr, _ := reg.AddAttribute(base.Handle, "Telemetry", "Raw")

	router := NewInterestMatcher(reg)

	// 50 federates subscribed at the root, 50 in the middle, 50 at the leaf
	for i := common.FederateHandle(1); i <= 50; i++ {
		_ = router.SubscribeObjectClass(i, base.Handle, []common.AttributeHandle{attr.Handle}, true)
		_ = router.SubscribeObjectClass(i+50, mid.Handle, []common.AttributeHandle{attr.Handle}, true)
		_ = router.SubscribeObjectClass(i+100, leaf.Handle, []common.AttributeHandle{attr.Handle}, true)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = router.GetAttributeSubscribers(leaf.Handle, attr.Handle)
	}
}

func TestInterestMatcher_DDMSpatialFiltering(t *testing.T) {
	reg := NewOMTRegistry()
	asset, _ := reg.AddObjectClass("TacticalAsset", HLAobjectRootHandle)
	posAttr, _ := reg.AddAttribute(asset.Handle, "Position", "Spatial")

	router := NewInterestMatcher(reg)

	// Fed 1: Global subscriber (receives updates from anywhere on Earth)
	_ = router.SubscribeObjectClass(1, asset.Handle, []common.AttributeHandle{posAttr.Handle}, true)

	// Fed 2: Regional subscriber inside Area Alpha [-50km, +50km]
	regAlpha, _ := NewSpatialRegionFromMetric(-50000, 50000, -50000, 50000, 0, 10000)
	_ = router.SubscribeObjectClassWithRegion(2, asset.Handle, []common.AttributeHandle{posAttr.Handle}, regAlpha)

	// Fed 3: Regional subscriber inside Area Bravo [+200km, +300km]
	regBravo, _ := NewSpatialRegionFromMetric(200000, 300000, 200000, 300000, 0, 10000)
	_ = router.SubscribeObjectClassWithRegion(3, asset.Handle, []common.AttributeHandle{posAttr.Handle}, regBravo)

	// Update 1: Entity inside Area Alpha (0, 0, 5000)
	ptAlpha := EncodeECEF(0, 0, 5000)
	subs1 := router.GetAttributeSubscribersInRegion(asset.Handle, posAttr.Handle, ptAlpha)
	sort.Slice(subs1, func(i, j int) bool { return subs1[i] < subs1[j] })

	// Should match Fed 1 (global) and Fed 2 (Alpha)
	expected1 := []common.FederateHandle{1, 2}
	if !reflect.DeepEqual(subs1, expected1) {
		t.Fatalf("expected subscribers %v, got %v for point in Area Alpha", expected1, subs1)
	}

	// Update 2: Entity inside Area Bravo (250000, 250000, 5000)
	ptBravo := EncodeECEF(250000, 250000, 5000)
	subs2 := router.GetAttributeSubscribersInRegion(asset.Handle, posAttr.Handle, ptBravo)
	sort.Slice(subs2, func(i, j int) bool { return subs2[i] < subs2[j] })

	// Should match Fed 1 (global) and Fed 3 (Bravo)
	expected2 := []common.FederateHandle{1, 3}
	if !reflect.DeepEqual(subs2, expected2) {
		t.Fatalf("expected subscribers %v, got %v for point in Area Bravo", expected2, subs2)
	}

	// Update 3: Entity in deep space / ocean outside both regions
	ptOutside := EncodeECEF(1000000, 1000000, 5000)
	subs3 := router.GetAttributeSubscribersInRegion(asset.Handle, posAttr.Handle, ptOutside)

	// Should match only Fed 1 (global)
	expected3 := []common.FederateHandle{1}
	if !reflect.DeepEqual(subs3, expected3) {
		t.Fatalf("expected subscribers %v, got %v for outside point", expected3, subs3)
	}
}

func BenchmarkInterestMatcher_DDMSpatialFiltering(b *testing.B) {
	reg := NewOMTRegistry()
	asset, _ := reg.AddObjectClass("TacticalAsset", HLAobjectRootHandle)
	posAttr, _ := reg.AddAttribute(asset.Handle, "Position", "Spatial")

	router := NewInterestMatcher(reg)
	_ = router.SubscribeObjectClass(1, asset.Handle, []common.AttributeHandle{posAttr.Handle}, true)

	regAlpha, _ := NewSpatialRegionFromMetric(-50000, 50000, -50000, 50000, 0, 10000)
	_ = router.SubscribeObjectClassWithRegion(2, asset.Handle, []common.AttributeHandle{posAttr.Handle}, regAlpha)

	code := EncodeECEF(0, 0, 5000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = router.GetAttributeSubscribersInRegion(asset.Handle, posAttr.Handle, code)
	}
}
