package me.falix.rubimod.item.armor;

import me.falix.rubimod.RubiMod;
import me.falix.rubimod.item.tools.ModToolTiers;
import net.minecraft.resources.Identifier;
import net.minecraft.resources.ResourceKey;
import net.minecraft.sounds.SoundEvents;
import net.minecraft.world.item.equipment.ArmorMaterial;
import net.minecraft.world.item.equipment.ArmorType;
import net.minecraft.world.item.equipment.EquipmentAsset;
import net.minecraft.world.item.equipment.EquipmentAssets;

import java.util.EnumMap;
import java.util.Map;

public final class ModArmorMaterials {

    /** Worn look: assets/rubi-mod/equipment/ruby.json. */
    public static final ResourceKey<EquipmentAsset> RUBY_ASSET = ResourceKey.create(EquipmentAssets.ROOT_ID,
            Identifier.fromNamespaceAndPath(RubiMod.MOD_ID, "ruby"));

    /** Diamond-level protection and durability (33), enchantability 15, toughness 2. */
    public static final ArmorMaterial RUBY = new ArmorMaterial(
            33,
            new EnumMap<>(Map.of(
                    ArmorType.HELMET, 3,
                    ArmorType.CHESTPLATE, 8,
                    ArmorType.LEGGINGS, 6,
                    ArmorType.BOOTS, 3,
                    ArmorType.BODY, 11)),
            15,
            SoundEvents.ARMOR_EQUIP_DIAMOND,
            2.0f,
            0.0f,
            ModToolTiers.RUBY_REPAIR,
            RUBY_ASSET);

    private ModArmorMaterials() {}

    /** Kept so RubiMod's init order still reads the same; the material needs no registration. */
    public static void registerArmorMaterials() {}
}
