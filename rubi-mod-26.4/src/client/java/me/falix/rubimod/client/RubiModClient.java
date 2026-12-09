package me.falix.rubimod.client;

import me.falix.rubimod.RubiMod;
import net.fabricmc.api.ClientModInitializer;
import net.minecraft.client.core.registries.BuiltInClientRegistries;
import net.minecraft.core.Registry;
import net.minecraft.resources.Identifier;

public class RubiModClient implements ClientModInitializer {

	/** Item model property "rubi-mod:charge" (range_dispatch): 0.0 (empty) to 1.0 (full), for optional charged textures. */
	public static final Identifier CHARGE_PROPERTY = Identifier.fromNamespaceAndPath(RubiMod.MOD_ID, "charge");

	@Override
	public void onInitializeClient() {
		OreHighlightRenderer.register();
		ChargeBarRenderer.register();
		Registry.register(BuiltInClientRegistries.RANGE_SELECT_ITEM_MODEL_PROPERTY_TYPE, CHARGE_PROPERTY, RubyChargeProperty.MAP_CODEC);
	}
}
