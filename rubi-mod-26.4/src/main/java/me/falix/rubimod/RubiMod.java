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
import me.falix.rubimod.sound.ModSounds;
import me.falix.rubimod.item.ModItems;
import me.falix.rubimod.item.armor.ModArmorMaterials;
import me.falix.rubimod.world.ModWorldGeneration;
import net.fabricmc.api.ModInitializer;
import net.fabricmc.fabric.api.creativetab.v1.CreativeModeTabEvents;
import net.fabricmc.fabric.api.networking.v1.PayloadTypeRegistry;
import net.minecraft.world.item.CreativeModeTabs;
import net.minecraft.world.item.Items;
import net.minecraft.world.level.block.Blocks;

public class RubiMod implements ModInitializer {

    public static final String MOD_ID = "rubi-mod";
    public static final Logger LOGGER = LoggerFactory.getLogger(MOD_ID);

    @Override
    public void onInitialize() {
        ModArmorMaterials.registerArmorMaterials(); // before items
        ModSounds.registerModSounds();
        ModDataComponents.registerDataComponents(); // before items that use it
        RubyToolCharging.register();
        RubyAbilities.register();
        RubyCellLaunches.register();
        PayloadTypeRegistry.clientboundPlay().register(OreHighlightPayload.TYPE, OreHighlightPayload.CODEC);
        ModItems.registerModItems();
        ModBlocks.registerModBlocks();
        ModBlockEntities.registerModBlockEntities(); // after blocks

        CreativeModeTabEvents.modifyOutputEvent(CreativeModeTabs.REDSTONE_BLOCKS).register(output -> {
            output.insertAfter(Blocks.CALIBRATED_SCULK_SENSOR, ModBlocks.RESONANCE_SENSOR);
            output.insertAfter(ModBlocks.RESONANCE_SENSOR, ModBlocks.RUBY_CELL);
        });

        CreativeModeTabEvents.modifyOutputEvent(CreativeModeTabs.FOOD_AND_DRINKS).register(output ->
                output.insertAfter(Items.ENCHANTED_GOLDEN_APPLE, ModItems.RUBY_HEART));

        CreativeModeTabEvents.modifyOutputEvent(CreativeModeTabs.INGREDIENTS).register(output -> {
            output.insertAfter(Items.DIAMOND, ModItems.RUBY);
            output.insertAfter(Items.AMETHYST_SHARD, ModItems.RUBY_SHARD);
        });

        CreativeModeTabEvents.modifyOutputEvent(CreativeModeTabs.BUILDING_BLOCKS).register(output ->
                output.insertAfter(Blocks.DIAMOND_BLOCK, ModBlocks.RUBY_BLOCK));

        CreativeModeTabEvents.modifyOutputEvent(CreativeModeTabs.NATURAL_BLOCKS).register(output -> {
            output.insertAfter(Blocks.DEEPSLATE_DIAMOND_ORE, ModBlocks.RUBY_ORE);
            output.insertAfter(ModBlocks.RUBY_ORE, ModBlocks.DEEPSLATE_RUBY_ORE);
        });

        CreativeModeTabEvents.modifyOutputEvent(CreativeModeTabs.COMBAT).register(output -> {
            output.insertAfter(Items.DIAMOND_SWORD, ModItems.RUBY_SWORD);
            output.insertAfter(Items.DIAMOND_BOOTS, ModItems.RUBY_HELMET);
            output.insertAfter(ModItems.RUBY_HELMET, ModItems.RUBY_CHESTPLATE);
            output.insertAfter(ModItems.RUBY_CHESTPLATE, ModItems.RUBY_LEGGINGS);
            output.insertAfter(ModItems.RUBY_LEGGINGS, ModItems.RUBY_BOOTS);
        });

        CreativeModeTabEvents.modifyOutputEvent(CreativeModeTabs.TOOLS_AND_UTILITIES).register(output -> {
            output.insertAfter(Items.DIAMOND_HOE, ModItems.RUBY_SHOVEL);
            output.insertAfter(ModItems.RUBY_SHOVEL, ModItems.RUBY_PICKAXE);
            output.insertAfter(ModItems.RUBY_PICKAXE, ModItems.RUBY_AXE);
            output.insertAfter(ModItems.RUBY_AXE, ModItems.RUBY_HOE);
        });

        ModWorldGeneration.generateModWorldGen();
    }
}
