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
import net.minecraft.core.registries.Registries;
import net.minecraft.resources.Identifier;
import net.minecraft.resources.ResourceKey;
import net.minecraft.world.effect.MobEffectInstance;
import net.minecraft.world.effect.MobEffects;
import net.minecraft.world.food.FoodProperties;
import net.minecraft.world.item.Item;
import net.minecraft.world.item.component.Consumable;
import net.minecraft.world.item.component.Consumables;
import net.minecraft.world.item.consume_effects.ApplyStatusEffectsConsumeEffect;
import net.minecraft.world.item.equipment.ArmorType;

import java.util.List;
import java.util.function.Function;

public class ModItems {

    public static final Item RUBY_SHARD = register("ruby_shard", Item::new, new Item.Properties());

    /**
     * Drunk like a honey bottle: Regeneration II (10 s), Strength I (30 s), Absorption I (60 s).
     * The honey bottle's glass bottle is returned by the crafting grid, so drinking gives none back.
     */
    public static final Item RUBY_HEART = register("ruby_heart", Item::new, new Item.Properties()
            .food(new FoodProperties.Builder().nutrition(0).saturationModifier(0f).alwaysEdible().build(),
                    Consumables.defaultDrink()
                            .hasConsumeParticles(false)
                            .onConsume(new ApplyStatusEffectsConsumeEffect(List.of(
                                    new MobEffectInstance(MobEffects.REGENERATION, 200, 1),
                                    new MobEffectInstance(MobEffects.STRENGTH, 600, 0),
                                    new MobEffectInstance(MobEffects.ABSORPTION, 1200, 0))))
                            .build()));

    // Material
    public static final Item RUBY = register("ruby", Item::new, new Item.Properties());

    // Armour (diamond durability factor 33; durability also makes it unstackable)
    public static final Item RUBY_HELMET = register("ruby_helmet", Item::new,
            new Item.Properties().humanoidArmor(ModArmorMaterials.RUBY, ArmorType.HELMET));
    public static final Item RUBY_CHESTPLATE = register("ruby_chestplate", Item::new,
            new Item.Properties().humanoidArmor(ModArmorMaterials.RUBY, ArmorType.CHESTPLATE));
    public static final Item RUBY_LEGGINGS = register("ruby_leggings", Item::new,
            new Item.Properties().humanoidArmor(ModArmorMaterials.RUBY, ArmorType.LEGGINGS));
    public static final Item RUBY_BOOTS = register("ruby_boots", Item::new,
            new Item.Properties().humanoidArmor(ModArmorMaterials.RUBY, ArmorType.BOOTS));

    // Tools (attack values as before: sword 3/-2.4, pickaxe 1/-2.8, axe 5/-3, shovel 1.5/-3, hoe -3/0)
    public static final Item RUBY_SWORD = register("ruby_sword", RubySwordItem::new,
            new Item.Properties().sword(ModToolTiers.RUBY, 3.0f, -2.4f));
    public static final Item RUBY_PICKAXE = register("ruby_pickaxe", RubyPickaxeItem::new,
            new Item.Properties().pickaxe(ModToolTiers.RUBY, 1.0f, -2.8f));
    public static final Item RUBY_AXE = register("ruby_axe", RubyAxeItem::new,
            new Item.Properties().axe(ModToolTiers.RUBY, 5.0f, -3.0f));
    public static final Item RUBY_SHOVEL = register("ruby_shovel", RubyShovelItem::new,
            new Item.Properties().shovel(ModToolTiers.RUBY, 1.5f, -3.0f));
    public static final Item RUBY_HOE = register("ruby_hoe", RubyHoeItem::new,
            new Item.Properties().hoe(ModToolTiers.RUBY, -3.0f, 0.0f));

    private static Item register(String name, Function<Item.Properties, Item> factory, Item.Properties properties) {
        ResourceKey<Item> key = ResourceKey.create(Registries.ITEM, Identifier.fromNamespaceAndPath(RubiMod.MOD_ID, name));
        return Registry.register(BuiltInRegistries.ITEM, key, factory.apply(properties.setId(key)));
    }

    public static void registerModItems() {
        RubiMod.LOGGER.info("Registrando items de " + RubiMod.MOD_ID);
    }
}
