package me.falix.rubimod.client;

import com.mojang.serialization.MapCodec;
import me.falix.rubimod.item.charge.RubyCharge;
import net.minecraft.client.Minecraft;
import net.minecraft.client.multiplayer.ClientLevel;
import net.minecraft.client.renderer.item.properties.numeric.RangeSelectItemModelProperty;
import net.minecraft.world.entity.ItemOwner;
import net.minecraft.world.item.ItemStack;
import org.jspecify.annotations.Nullable;

/**
 * Item model property {@code "rubi-mod:charge"} for {@code minecraft:range_dispatch}
 * item models: 0.0 (empty) to 1.0 (full), for optional charged textures.
 */
public record RubyChargeProperty() implements RangeSelectItemModelProperty {

    public static final MapCodec<RubyChargeProperty> MAP_CODEC = MapCodec.unit(new RubyChargeProperty());

    @Override
    public float get(ItemStack stack, @Nullable ClientLevel level, @Nullable ItemOwner owner, int seed) {
        ClientLevel world = level != null ? level : Minecraft.getInstance().level;
        return world == null ? 0f : RubyCharge.get(stack, world) / (float) RubyCharge.CAPACITY;
    }

    @Override
    public MapCodec<RubyChargeProperty> type() {
        return MAP_CODEC;
    }
}
