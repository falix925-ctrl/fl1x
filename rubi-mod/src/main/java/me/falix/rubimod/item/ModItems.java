package me.falix.rubimod.item;

import me.falix.rubimod.RubiMod;
import me.falix.rubimod.item.armor.ModArmorMaterials;
import me.falix.rubimod.item.tools.ModToolTiers;
import me.falix.rubimod.item.tools.RubyAxeItem;
import me.falix.rubimod.item.tools.RubyHoeItem;
import me.falix.rubimod.item.tools.RubyPickaxeItem;
import me.falix.rubimod.item.tools.RubyShovelItem;
import me.falix.rubimod.item.tools.RubySwordItem;
import net.minecraft.core.Registry;
import net.minecraft.core.registries.BuiltInRegistries;
import net.minecraft.resources.ResourceLocation;
import net.minecraft.world.food.FoodProperties;
import net.minecraft.world.item.*;

public class ModItems {

        public static final Item RUBY_SHARD = register("ruby_shard",
        new Item(new Item.Properties()));

       public static final Item RUBY_HEART = register("ruby_heart",
        new RubyHeartItem(new Item.Properties()
                .food(new FoodProperties.Builder()
                        .nutrition(0)
                        .saturationModifier(0f)
                        .alwaysEdible()
                        .build())));

    // Material
    public static final Item RUBY = register("ruby", new Item(new Item.Properties()));

    // Armadura
    /** Durability factor (vanilla: iron 15, diamond 33, netherite 37). Giving durability also makes armor unstackable. */
    private static final int RUBY_ARMOR_DURABILITY = 33;

    public static final Item RUBY_HELMET = register("ruby_helmet",
            new ArmorItem(ModArmorMaterials.RUBY, ArmorItem.Type.HELMET,
                    new Item.Properties().durability(ArmorItem.Type.HELMET.getDurability(RUBY_ARMOR_DURABILITY))));
    public static final Item RUBY_CHESTPLATE = register("ruby_chestplate",
            new ArmorItem(ModArmorMaterials.RUBY, ArmorItem.Type.CHESTPLATE,
                    new Item.Properties().durability(ArmorItem.Type.CHESTPLATE.getDurability(RUBY_ARMOR_DURABILITY))));
    public static final Item RUBY_LEGGINGS = register("ruby_leggings",
            new ArmorItem(ModArmorMaterials.RUBY, ArmorItem.Type.LEGGINGS,
                    new Item.Properties().durability(ArmorItem.Type.LEGGINGS.getDurability(RUBY_ARMOR_DURABILITY))));
    public static final Item RUBY_BOOTS = register("ruby_boots",
            new ArmorItem(ModArmorMaterials.RUBY, ArmorItem.Type.BOOTS,
                    new Item.Properties().durability(ArmorItem.Type.BOOTS.getDurability(RUBY_ARMOR_DURABILITY))));

    // Armas y herramientas
    public static final Item RUBY_SWORD = register("ruby_sword",
            new RubySwordItem(ModToolTiers.RUBY, new Item.Properties()
                    .attributes(SwordItem.createAttributes(ModToolTiers.RUBY, 3, -2.4f))));
    public static final Item RUBY_PICKAXE = register("ruby_pickaxe",
            new RubyPickaxeItem(ModToolTiers.RUBY, new Item.Properties()
                    .attributes(PickaxeItem.createAttributes(ModToolTiers.RUBY, 1, -2.8f))));
    public static final Item RUBY_AXE = register("ruby_axe",
            new RubyAxeItem(ModToolTiers.RUBY, new Item.Properties()
                    .attributes(AxeItem.createAttributes(ModToolTiers.RUBY, 5, -3.0f))));
    public static final Item RUBY_SHOVEL = register("ruby_shovel",
            new RubyShovelItem(ModToolTiers.RUBY, new Item.Properties()
                    .attributes(ShovelItem.createAttributes(ModToolTiers.RUBY, 1.5f, -3.0f))));
    public static final Item RUBY_HOE = register("ruby_hoe",
            new RubyHoeItem(ModToolTiers.RUBY, new Item.Properties()
                    .attributes(HoeItem.createAttributes(ModToolTiers.RUBY, -3, 0.0f))));

    private static Item register(String name, Item item) {
        return Registry.register(BuiltInRegistries.ITEM,
                ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, name), item);
    }

    public static void registerModItems() {
        RubiMod.LOGGER.info("Registrando items de " + RubiMod.MOD_ID);
    }
}