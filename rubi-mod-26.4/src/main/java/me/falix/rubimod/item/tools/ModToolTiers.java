package me.falix.rubimod.item.tools;

import me.falix.rubimod.RubiMod;
import net.minecraft.core.registries.Registries;
import net.minecraft.resources.Identifier;
import net.minecraft.tags.BlockTags;
import net.minecraft.tags.TagKey;
import net.minecraft.world.item.Item;
import net.minecraft.world.item.ToolMaterial;

public final class ModToolTiers {

    /** Items that repair Ruby tools and armour (data/rubi-mod/tags/item/ruby_tool_materials.json). */
    public static final TagKey<Item> RUBY_REPAIR = TagKey.create(Registries.ITEM,
            Identifier.fromNamespaceAndPath(RubiMod.MOD_ID, "ruby_tool_materials"));

    /** Between diamond and netherite: 1500 uses, speed 9, +3.5 damage, enchantability 15. */
    public static final ToolMaterial RUBY = new ToolMaterial(
            BlockTags.INCORRECT_FOR_DIAMOND_TOOL, 1500, 9.0f, 3.5f, 15, RUBY_REPAIR);

    private ModToolTiers() {}
}
