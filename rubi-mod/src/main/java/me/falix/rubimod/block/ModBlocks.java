package me.falix.rubimod.block;

import me.falix.rubimod.RubiMod;
import me.falix.rubimod.block.charge.RubyCellBlock;
import me.falix.rubimod.block.resonance.ResonanceSensorBlock;
import net.minecraft.core.Registry;
import net.minecraft.core.registries.BuiltInRegistries;
import net.minecraft.resources.ResourceLocation;
import net.minecraft.util.valueproviders.UniformInt;
import net.minecraft.world.item.BlockItem;
import net.minecraft.world.item.Item;
import net.minecraft.world.level.block.Block;
import net.minecraft.world.level.block.DropExperienceBlock;
import net.minecraft.world.level.block.SoundType;
import net.minecraft.world.level.block.state.BlockBehaviour;
import net.minecraft.world.level.block.state.properties.NoteBlockInstrument;
import net.minecraft.world.level.material.MapColor;


public class ModBlocks {

    // Ores mirror vanilla diamond/emerald ores: 3-7 XP, stone 3.0 / deepslate 4.5 hardness.
    public static final Block RUBY_ORE = register("ruby_ore",
        new DropExperienceBlock(UniformInt.of(3, 7), BlockBehaviour.Properties.of()
                .mapColor(MapColor.STONE)
                .instrument(NoteBlockInstrument.BASEDRUM)
                .strength(3.0f, 3.0f)
                .requiresCorrectToolForDrops()));

    public static final Block DEEPSLATE_RUBY_ORE = register("deepslate_ruby_ore",
        new DropExperienceBlock(UniformInt.of(3, 7), BlockBehaviour.Properties.of()
                .mapColor(MapColor.DEEPSLATE)
                .instrument(NoteBlockInstrument.BASEDRUM)
                .strength(4.5f, 3.0f)
                .sound(SoundType.DEEPSLATE)
                .requiresCorrectToolForDrops()));

    public static final Block RUBY_BLOCK = register("ruby_block",
        new Block(BlockBehaviour.Properties.of()
                .strength(5.0f, 6.0f)
                .requiresCorrectToolForDrops())); // Dureza similar al bloque de diamante, requiere pico de hierro o superior

    public static final Block RESONANCE_SENSOR = register("resonance_sensor",
        new ResonanceSensorBlock(BlockBehaviour.Properties.of()
                .mapColor(MapColor.COLOR_RED)
                .strength(1.5f, 6.0f)
                .sound(SoundType.AMETHYST)
                .requiresCorrectToolForDrops()));

    // Light grows with charge stage (0, 3, 6, 9, 12).
    public static final Block RUBY_CELL = register("ruby_cell",
        new RubyCellBlock(BlockBehaviour.Properties.of()
                .mapColor(MapColor.COLOR_RED)
                .strength(1.5f, 6.0f)
                .sound(SoundType.AMETHYST)
                .lightLevel(state -> state.getValue(RubyCellBlock.CHARGE) * 3)
                .requiresCorrectToolForDrops()));

    private static Block register(String name, Block block) {
        Registry.register(BuiltInRegistries.ITEM, ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, name),
                new BlockItem(block, new Item.Properties()));
        return Registry.register(BuiltInRegistries.BLOCK, ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, name), block);
    }

    public static void registerModBlocks() {
        RubiMod.LOGGER.info("Bloques registrados - " + RubiMod.MOD_ID);
    }
}
