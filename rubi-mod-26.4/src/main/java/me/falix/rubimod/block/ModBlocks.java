package me.falix.rubimod.block;

import me.falix.rubimod.RubiMod;
import me.falix.rubimod.block.charge.RubyCellBlock;
import me.falix.rubimod.block.resonance.ResonanceSensorBlock;
import net.minecraft.core.Registry;
import net.minecraft.core.registries.BuiltInRegistries;
import net.minecraft.core.registries.Registries;
import net.minecraft.resources.Identifier;
import net.minecraft.resources.ResourceKey;
import net.minecraft.util.valueproviders.UniformInt;
import net.minecraft.world.item.BlockItem;
import net.minecraft.world.item.Item;
import net.minecraft.world.level.block.Block;
import net.minecraft.world.level.block.DropExperienceBlock;
import net.minecraft.world.level.block.sounds.BlockSoundSets;
import net.minecraft.world.level.block.state.BlockBehaviour;
import net.minecraft.world.level.block.state.properties.NoteBlockInstrument;
import net.minecraft.world.level.material.MapColor;

import java.util.function.Function;

public class ModBlocks {

    // Ores mirror vanilla diamond/emerald ores: 3-7 XP, stone 3.0 / deepslate 4.5 hardness.
    public static final Block RUBY_ORE = register("ruby_ore",
            p -> new DropExperienceBlock(UniformInt.of(3, 7), p),
            BlockBehaviour.Properties.of()
                    .mapColor(MapColor.STONE)
                    .instrument(NoteBlockInstrument.BASEDRUM)
                    .strength(3.0f, 3.0f)
                    .requiresCorrectToolForDrops());

    public static final Block DEEPSLATE_RUBY_ORE = register("deepslate_ruby_ore",
            p -> new DropExperienceBlock(UniformInt.of(3, 7), p),
            BlockBehaviour.Properties.of()
                    .mapColor(MapColor.DEEPSLATE)
                    .instrument(NoteBlockInstrument.BASEDRUM)
                    .strength(4.5f, 3.0f)
                    .sound(BlockSoundSets.DEEPSLATE)
                    .requiresCorrectToolForDrops());

    // Similar to a diamond block: needs an iron pickaxe or better.
    public static final Block RUBY_BLOCK = register("ruby_block",
            Block::new,
            BlockBehaviour.Properties.of()
                    .strength(5.0f, 6.0f)
                    .requiresCorrectToolForDrops());

    public static final Block RESONANCE_SENSOR = register("resonance_sensor",
            ResonanceSensorBlock::new,
            BlockBehaviour.Properties.of()
                    .mapColor(MapColor.COLOR_RED)
                    .strength(1.5f, 6.0f)
                    .sound(BlockSoundSets.AMETHYST_BLOCK)
                    .requiresCorrectToolForDrops());

    // Light grows with charge stage (0, 3, 6, 9, 12).
    public static final Block RUBY_CELL = register("ruby_cell",
            RubyCellBlock::new,
            BlockBehaviour.Properties.of()
                    .mapColor(MapColor.COLOR_RED)
                    .strength(1.5f, 6.0f)
                    .sound(BlockSoundSets.AMETHYST_BLOCK)
                    .lightLevel(state -> state.getValue(RubyCellBlock.CHARGE) * 3)
                    .requiresCorrectToolForDrops());

    /** Registers a block and its block item under the same id (blocks and items need their id before construction). */
    private static Block register(String name, Function<BlockBehaviour.Properties, Block> factory, BlockBehaviour.Properties properties) {
        Identifier id = Identifier.fromNamespaceAndPath(RubiMod.MOD_ID, name);
        ResourceKey<Block> blockKey = ResourceKey.create(Registries.BLOCK, id);
        Block block = Registry.register(BuiltInRegistries.BLOCK, blockKey, factory.apply(properties.setId(blockKey)));

        ResourceKey<Item> itemKey = ResourceKey.create(Registries.ITEM, id);
        BlockItem item = new BlockItem(block, new Item.Properties().setId(itemKey).useBlockDescriptionPrefix());
        item.registerBlocks(Item.BY_BLOCK, item);
        Registry.register(BuiltInRegistries.ITEM, itemKey, item);
        return block;
    }

    public static void registerModBlocks() {
        RubiMod.LOGGER.info("Bloques registrados - " + RubiMod.MOD_ID);
    }
}
