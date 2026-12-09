package me.falix.rubimod.item.armor;

import me.falix.rubimod.RubiMod;
import me.falix.rubimod.item.ModItems;
import net.minecraft.core.Holder;
import net.minecraft.core.Registry;
import net.minecraft.core.registries.BuiltInRegistries;
import net.minecraft.resources.ResourceLocation;
import net.minecraft.sounds.SoundEvents;
import net.minecraft.world.item.ArmorItem;
import net.minecraft.world.item.ArmorMaterial;
import net.minecraft.world.item.crafting.Ingredient;

import java.util.List;
import java.util.Map;

public class ModArmorMaterials {

    public static Holder<ArmorMaterial> RUBY;

    public static void registerArmorMaterials() {
        RUBY = Registry.registerForHolder(
            BuiltInRegistries.ARMOR_MATERIAL,
            ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, "ruby"),
            new ArmorMaterial(
                Map.of(
                    ArmorItem.Type.HELMET, 3,
                    ArmorItem.Type.CHESTPLATE, 8,
                    ArmorItem.Type.LEGGINGS, 6,
                    ArmorItem.Type.BOOTS, 3,
                    ArmorItem.Type.BODY, 11
                ),
                15,
                SoundEvents.ARMOR_EQUIP_DIAMOND,
                () -> Ingredient.of(ModItems.RUBY),
                List.of(new ArmorMaterial.Layer(
                    ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, "ruby")
                )),
                2.0f,
                0.0f
            )
        );
    }
}