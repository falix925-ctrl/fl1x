package me.falix.rubimod.client;

import me.falix.rubimod.RubiMod;
import me.falix.rubimod.item.ModItems;
import me.falix.rubimod.item.charge.RubyCharge;
import net.fabricmc.api.ClientModInitializer;
import net.minecraft.client.renderer.item.ItemProperties;
import net.minecraft.resources.ResourceLocation;
import net.minecraft.world.item.Item;

public class RubiModClient implements ClientModInitializer {

	/** Item model property "rubi-mod:charge": 0.0 (empty) to 1.0 (full), for optional charged textures. */
	public static final ResourceLocation CHARGE_PROPERTY = ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, "charge");

	@Override
	public void onInitializeClient() {
		OreHighlightRenderer.register();

		for (Item tool : new Item[] {ModItems.RUBY_SWORD, ModItems.RUBY_PICKAXE, ModItems.RUBY_AXE,
				ModItems.RUBY_SHOVEL, ModItems.RUBY_HOE}) {
			ItemProperties.register(tool, CHARGE_PROPERTY, (stack, level, entity, seed) -> {
				if (level == null && entity != null) {
					level = (net.minecraft.client.multiplayer.ClientLevel) entity.level();
				}
				if (level == null) {
					level = net.minecraft.client.Minecraft.getInstance().level;
				}
				return level == null ? 0f : RubyCharge.get(stack, level) / (float) RubyCharge.CAPACITY;
			});
		}
	}
}
