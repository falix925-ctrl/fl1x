package me.falix.rubimod.item.charge;

import me.falix.rubimod.RubiMod;
import net.minecraft.core.Registry;
import net.minecraft.core.component.DataComponentType;
import net.minecraft.core.registries.BuiltInRegistries;
import net.minecraft.resources.ResourceLocation;

public class ModDataComponents {

    public static final DataComponentType<RubyCharge> RUBY_CHARGE = Registry.register(
            BuiltInRegistries.DATA_COMPONENT_TYPE,
            ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, "ruby_charge"),
            DataComponentType.<RubyCharge>builder()
                    .persistent(RubyCharge.CODEC)
                    .networkSynchronized(RubyCharge.STREAM_CODEC)
                    .build());

    public static void registerDataComponents() {
        RubiMod.LOGGER.info("Componentes registrados - " + RubiMod.MOD_ID);
    }
}
