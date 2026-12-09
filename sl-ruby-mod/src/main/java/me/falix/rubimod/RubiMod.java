package me.falix.rubimod;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import me.falix.rubimod.block.ModBlocks;
import me.falix.rubimod.block.charge.RubyCellLaunches;
import me.falix.rubimod.block.entity.ModBlockEntities;
import me.falix.rubimod.item.charge.ModDataComponents;
import me.falix.rubimod.item.charge.RubyToolCharging;
import me.falix.rubimod.item.tools.RubyAbilities;
import me.falix.rubimod.network.OreHighlightPayload;
import net.fabricmc.fabric.api.networking.v1.PayloadTypeRegistry;
import me.falix.rubimod.sound.ModSounds;
import me.falix.rubimod.item.ModItems;
import me.falix.rubimod.item.armor.ModArmorMaterials;
import me.falix.rubimod.world.ModWorldGeneration;
import net.fabricmc.api.ModInitializer;
import net.fabricmc.fabric.api.itemgroup.v1.ItemGroupEvents;
import net.minecraft.world.item.CreativeModeTabs;
import net.minecraft.world.item.Items;
import net.minecraft.world.level.block.Blocks;

public class RubiMod implements ModInitializer {

    public static final String MOD_ID = "rubi-mod";
    public static final Logger LOGGER = LoggerFactory.getLogger(MOD_ID);

    @Override
    public void onInitialize() {
        ModArmorMaterials.registerArmorMaterials(); // ← antes que los items
        ModSounds.registerModSounds();
        ModDataComponents.registerDataComponents(); // before items that use it
        RubyToolCharging.register();
        RubyAbilities.register();
        RubyCellLaunches.register();
        PayloadTypeRegistry.playS2C().register(OreHighlightPayload.TYPE, OreHighlightPayload.CODEC);
        ModItems.registerModItems();
        ModBlocks.registerModBlocks();
        ModBlockEntities.registerModBlockEntities(); // after blocks

        ItemGroupEvents.modifyEntriesEvent(CreativeModeTabs.REDSTONE_BLOCKS).register(entries -> {
            entries.addAfter(Blocks.CALIBRATED_SCULK_SENSOR, ModBlocks.RESONANCE_SENSOR);
            entries.addAfter(ModBlocks.RESONANCE_SENSOR, ModBlocks.RUBY_CELL);
        });

        ItemGroupEvents.modifyEntriesEvent(CreativeModeTabs.FOOD_AND_DRINKS).register(entries -> {
            entries.addAfter(Items.ENCHANTED_GOLDEN_APPLE, ModItems.RUBY_HEART); // ← nuevo
    });

       ItemGroupEvents.modifyEntriesEvent(CreativeModeTabs.INGREDIENTS).register(entries -> {
        entries.addAfter(Items.DIAMOND, ModItems.RUBY);
        entries.addAfter(Items.AMETHYST_SHARD, ModItems.RUBY_SHARD);    // ← nuevo
       });

        ItemGroupEvents.modifyEntriesEvent(CreativeModeTabs.BUILDING_BLOCKS).register(entries -> {
            entries.addAfter(Blocks.DIAMOND_BLOCK, ModBlocks.RUBY_BLOCK);
        });

        ItemGroupEvents.modifyEntriesEvent(CreativeModeTabs.NATURAL_BLOCKS).register(entries -> {
            entries.addAfter(Blocks.DEEPSLATE_DIAMOND_ORE, ModBlocks.RUBY_ORE);
            entries.addAfter(ModBlocks.RUBY_ORE, ModBlocks.DEEPSLATE_RUBY_ORE);
        });

        ItemGroupEvents.modifyEntriesEvent(CreativeModeTabs.COMBAT).register(entries -> {
            entries.addAfter(Items.DIAMOND_SWORD, ModItems.RUBY_SWORD);
            entries.addAfter(ModItems.RUBY_SWORD, ModItems.RUBY_PICKAXE);
            entries.addAfter(ModItems.RUBY_PICKAXE, ModItems.RUBY_AXE);
            entries.addAfter(ModItems.RUBY_AXE, ModItems.RUBY_SHOVEL);
            entries.addAfter(ModItems.RUBY_SHOVEL, ModItems.RUBY_HOE);
            entries.addAfter(Items.DIAMOND_BOOTS, ModItems.RUBY_HELMET);
            entries.addAfter(ModItems.RUBY_HELMET, ModItems.RUBY_CHESTPLATE);
            entries.addAfter(ModItems.RUBY_CHESTPLATE, ModItems.RUBY_LEGGINGS);
            entries.addAfter(ModItems.RUBY_LEGGINGS, ModItems.RUBY_BOOTS);
        });

        ModWorldGeneration.generateModWorldGen();
    }
}