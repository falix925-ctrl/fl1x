package me.falix.rubimod.block.entity;

import me.falix.rubimod.RubiMod;
import me.falix.rubimod.block.ModBlocks;
import me.falix.rubimod.block.charge.RubyCellBlockEntity;
import me.falix.rubimod.block.resonance.ResonanceSensorBlockEntity;
import net.minecraft.core.Registry;
import net.minecraft.core.registries.BuiltInRegistries;
import net.minecraft.resources.ResourceLocation;
import net.minecraft.world.level.block.entity.BlockEntityType;

public class ModBlockEntities {

    public static final BlockEntityType<ResonanceSensorBlockEntity> RESONANCE_SENSOR = Registry.register(
            BuiltInRegistries.BLOCK_ENTITY_TYPE,
            ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, "resonance_sensor"),
            BlockEntityType.Builder.of(ResonanceSensorBlockEntity::new, ModBlocks.RESONANCE_SENSOR).build(null));

    public static final BlockEntityType<RubyCellBlockEntity> RUBY_CELL = Registry.register(
            BuiltInRegistries.BLOCK_ENTITY_TYPE,
            ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, "ruby_cell"),
            BlockEntityType.Builder.of(RubyCellBlockEntity::new, ModBlocks.RUBY_CELL).build(null));

    public static void registerModBlockEntities() {
        RubiMod.LOGGER.info("Block entities registrados - " + RubiMod.MOD_ID);
    }
}
